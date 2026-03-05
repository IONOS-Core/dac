package pcap

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/netip"
	"os"

	"github.com/IONOS-Core/dac/internal/types"
	"github.com/IONOS-Core/dac/internal/utils/generic_ip"
	"github.com/IONOS-Core/dac/internal/utils/worker_pool"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcapgo"
)

var _ types.DNSInput = (*PcapInput)(nil)

func init() {
	// We override the DNS layer here to avoid gopacket trying to decode it implicitly. This saves a lot of unnecessary allocations.
	gopacket.OverrideLayerType(107, gopacket.LayerTypeMetadata{Name: "DNS", Decoder: gopacket.DecodeFunc(func(b []byte, pb gopacket.PacketBuilder) error { return nil })})
}

type PcapInput struct {
	ctx  context.Context
	stop context.CancelFunc

	workers *worker_pool.WorkerPool
	metrics types.MetricCollector
}

func (p *PcapInput) Configure(ctx context.Context, stop context.CancelFunc, metrics types.MetricCollector) error {
	p.ctx = ctx
	p.stop = stop
	p.metrics = metrics
	p.workers = worker_pool.NewWorkerPool(inputWorkers, 512, nil)

	if _, err := os.Stat(pcapFilePath); errors.Is(err, os.ErrNotExist) {
		slog.Error("pcap file does not exist", "path", pcapFilePath)

		return err
	}

	return nil
}

func (p *PcapInput) Process(out chan<- types.DNSPacket) error { // nolint: funlen
	var err error

	slog.Debug("start pcap processing", slog.String("path", pcapFilePath))

	f, err := os.Open(pcapFilePath) // nolint: gosec
	if err != nil {
		slog.Error("failed to open pcap file", "error", err)

		return err
	}
	defer func() {
		if err = f.Close(); err != nil {
			slog.Error("failed to close pcap file", "error", err)
		}
	}()

	r, err := pcapgo.NewReader(f)
	if err != nil {
		slog.Error("failed to create pcap reader", "error", err)

		return err
	}

	for {
		pData := packetRawDataPool.Get().(*[]byte)
		data, ci, err := r.ZeroCopyReadPacketData()
		if err != nil {
			packetRawDataPool.Put(pData)
			if errors.Is(err, io.EOF) {
				break
			}
			slog.Debug("failed to read packet data", "error", err)

			continue
		}

		cnt++
		p.metrics.IncrementPacketsRead()

		if len(data) > len(*pData) {
			*pData = make([]byte, len(data))
		}

		pktData := (*pData)[:len(data)]
		copy(pktData, data)

		meta := packetMetadataPool.Get().(*packetMetadata)
		meta.timestamp = ci.Timestamp

		p.workers.Submit(func() {
			processPacketData(out, pktData, meta, p.metrics)
			packetRawDataPool.Put(pData)
			packetMetadataPool.Put(meta)
		})
	}

	slog.Debug("finished reading packets from pcap file", "path", pcapFilePath)

	p.workers.StopAndWait()

	close(out)

	slog.Info("pcap input processing completed", slog.Int("packets", cnt))

	return nil
}

func processPacketData(out chan<- types.DNSPacket, data []byte, meta *packetMetadata, metrics types.MetricCollector) { // nolint: funlen,cyclop
	state := parserPool.Get().(*parserState)
	state.reset()

	var ipVersion types.IPProtocol
	var protocol = types.UDP
	var srcIP, dstIP netip.Addr
	var srcPort, dstPort uint16

	// We're not decoding the DNS layer, because we decode it with miekg/dns for better performance
	if err := state.parser.DecodeLayers(data, &state.decodedLayers); err != nil {
		// We want to ignore decoding errors here, as not all packets will be DNS packets
		slog.Debug("failed to decode DNS packet layers", "error", err)
	}

	for _, layerType := range state.decodedLayers {
		switch layerType {
		case generic_ip.LayerType:
			switch state.ipLayer.LayerType() {
			case layers.LayerTypeIPv4:
				ipVersion = 4
				srcIP, dstIP = generic_ip.ExtractIPv4(state.ipLayer, ipv4Prefix)
			case layers.LayerTypeIPv6:
				ipVersion = 6
				srcIP, dstIP = generic_ip.ExtractIPv6(state.ipLayer, ipv6Prefix)
			}
		case layers.LayerTypeUDP:
			srcPort = uint16(state.udpLayer.SrcPort)
			dstPort = uint16(state.udpLayer.DstPort)
			state.dnsMsg.Data = state.udpLayer.Payload
			if err := state.dnsMsg.Unpack(); err != nil {
				slog.Debug("failed to unpack raw DNS message from udp layer", "error", err)
				metrics.IncrementPacketsProcessingErrors()

				return
			}
		case layers.LayerTypeTCP:
			protocol = types.TCP
			srcPort = uint16(state.tcpLayer.SrcPort)
			dstPort = uint16(state.tcpLayer.DstPort)
			state.dnsMsg.Data = state.tcpLayer.Payload
			if err := state.dnsMsg.Unpack(); err != nil {
				slog.Debug("failed to unpack raw DNS message from tcp layer", "error", err)
				metrics.IncrementPacketsProcessingErrors()

				return
			}
		default:
			slog.Debug("unknown layer type")

			return
		}
	}

	dnsMsgCopy := state.dnsMsg.Copy()
	parserPool.Put(state)

	dnsPacket := types.DNSPacket{
		Timestamp:         meta.timestamp,
		IPProtocolVersion: ipVersion,
		TransportProtocol: protocol,
		SrcIP:             srcIP,
		SrcPort:           srcPort,
		DstIP:             dstIP,
		DstPort:           dstPort,
		RawDNSMessage:     dnsMsgCopy,
	}

	metrics.IncrementPacketsProcessed()

	out <- dnsPacket
}
