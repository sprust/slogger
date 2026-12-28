package transport

import (
	"encoding/json"
	"testing"
)

func TestDecodeWireMessages(t *testing.T) {
	var auth AuthMessage

	if err := json.Unmarshal([]byte(`{"t":"token"}`), &auth); err != nil || auth.ApiToken != "token" {
		t.Fatalf("unexpected auth: %+v, %v", auth, err)
	}

	var message TracesMessage

	payload := `{"c":"[{\"tid\":\"trace-1\",\"isP\":true,\"pid\":7,\"dt\":{\"id\":9007199254740993,\"amount\":500.0}}]","u":"[{\"tid\":\"trace-1\",\"st\":\"success\",\"dur\":0,\"dt\":null}]"}`

	if err := json.Unmarshal([]byte(payload), &message); err != nil {
		t.Fatal(err)
	}

	creating, updating, err := message.Decode()

	if err != nil || len(creating) != 1 || len(updating) != 1 {
		t.Fatalf("unexpected decoded traces: %+v, %+v, %v", creating, updating, err)
	}

	if creating[0].TraceId != "trace-1" || string(creating[0].Data.Raw) != `{"id":9007199254740993,"amount":500.0}` {
		t.Fatalf("create payload changed: %+v", creating[0])
	}

	if creating[0].IsParent == nil || !*creating[0].IsParent || creating[0].Pid == nil || *creating[0].Pid != 7 {
		t.Fatalf("optional create fields changed: %+v", creating[0])
	}

	if updating[0].TraceId != "trace-1" || updating[0].Status != "success" ||
		updating[0].Duration == nil || *updating[0].Duration != 0 || !updating[0].Data.IsNull() {
		t.Fatalf("update payload changed: %+v", updating[0])
	}
}

func TestEmptyTraceMessages(t *testing.T) {
	for _, value := range []string{"", "[]", "null"} {
		message := TracesMessage{Creating: value, Updating: value}
		creating, updating, err := message.Decode()

		if err != nil || len(creating) != 0 || len(updating) != 0 {
			t.Fatalf("empty message %q returned traces or an error: %v", value, err)
		}
	}
}

func TestMalformedTraceMessagesReturnNoPartialBatch(t *testing.T) {
	for _, message := range []TracesMessage{
		{Creating: "{"},
		{Updating: "{"},
		{Creating: `[{"tid":"valid"}]`, Updating: "{"},
		{Creating: `{}`},
	} {
		creating, updating, err := message.Decode()

		if err == nil || creating != nil || updating != nil {
			t.Fatalf("malformed message accepted: %+v", message)
		}
	}
}
