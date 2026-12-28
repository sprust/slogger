package entities

import (
	"bytes"
	"encoding/json"
	"slogger/internal/helpers/json_helper"
	"unicode/utf8"
)

// Data is a trace's `dt` as the client sent it, byte for byte: nothing looks inside it, and
// the message it came in was validated as a whole.
type Data struct {
	Raw json.RawMessage
}

// UnmarshalJSON copies: encoding/json does not promise the bytes outlive the call. Invalid
// UTF-8, which can only sit inside a string, becomes U+FFFD: ClickHouse refuses the whole insert.
func (d *Data) UnmarshalJSON(data []byte) error {
	if !utf8.Valid(data) {
		d.Raw = bytes.ToValidUTF8(data, []byte("\uFFFD"))

		return nil
	}

	d.Raw = append(json.RawMessage(nil), data...)

	return nil
}

// IsNull says whether there is no data: the field was not sent, or was sent as null.
func (d Data) IsNull() bool {
	return json_helper.IsNullJson(d.Raw)
}
