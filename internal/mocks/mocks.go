package mocks

//go:generate mockgen -source=../types/dns_input.go -destination=dns_input_mock.go -package=mocks
//go:generate mockgen -source=../types/dns_output.go -destination=dns_output_mock.go -package=mocks
//go:generate mockgen -source=../types/metric_collector.go -destination=metric_collector_mock.go -package=mocks
