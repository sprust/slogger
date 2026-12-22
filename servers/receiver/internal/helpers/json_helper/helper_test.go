package json_helper

import "testing"

func TestWhatCountsAsEmpty(t *testing.T) {
	cases := map[string]bool{
		``:          true,
		`null`:      true,
		` null `:    true,
		`[]`:        true,
		`{}`:        true,
		`[ ]`:       true,
		`{ }`:       true,
		`[0]`:       false,
		`{"a":1}`:   false,
		`""`:        false,
		`0`:         false,
		`false`:     false,
		`"[]"`:      false,
		`[1,"two"]`: false,
	}

	for raw, expected := range cases {
		if IsEmptyJson([]byte(raw)) != expected {
			t.Fatalf("%q: expected empty = %v", raw, expected)
		}
	}
}

func TestWhatCountsAsAnObject(t *testing.T) {
	cases := map[string]bool{
		`{"a":1}`:   true,
		` {}`:       true,
		`[{}]`:      false,
		`"{"`:       false,
		`{"broken"`: false,
		`{invalid}`: false,
		`null`:      false,
		``:          false,
	}

	for raw, expected := range cases {
		if IsObjectJson([]byte(raw)) != expected {
			t.Fatalf("%q: expected object = %v", raw, expected)
		}
	}
}
