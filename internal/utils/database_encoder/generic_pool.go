package database_encoder

import (
	"bytes"
	"sync"

	"github.com/goccy/go-json"
)

type jsonEncoder struct {
	buf *bytes.Buffer
	enc *json.Encoder
}

var encoderPool = sync.Pool{
	New: func() any {
		buf := bytes.NewBuffer(make([]byte, 0, 192))
		enc := json.NewEncoder(buf)
		enc.SetEscapeHTML(false)

		return &jsonEncoder{buf: buf, enc: enc}
	},
}
