/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package validate

import (
	"bytes"
	"encoding"
	"encoding/json"
	"encoding/xml"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"
)

type decodeText string

func (d *decodeText) UnmarshalText(b []byte) error {
	*d = decodeText(b)
	return nil
}

type decodeBinary []byte

func (d *decodeBinary) UnmarshalBinary(b []byte) error {
	*d = append((*d)[:0], b...)
	return nil
}

type decodeJSON string

func (d *decodeJSON) UnmarshalJSON(b []byte) error {
	var value string
	if err := json.Unmarshal(b, &value); err != nil {
		return err
	}
	*d = decodeJSON(value)
	return nil
}

type decodeXML string

func (d *decodeXML) UnmarshalXML(dec *xml.Decoder, start xml.StartElement) error {
	var value string
	if err := dec.DecodeElement(&value, &start); err != nil {
		return err
	}
	*d = decodeXML(value)
	return nil
}

var (
	_ encoding.TextUnmarshaler   = (*decodeText)(nil)
	_ encoding.BinaryUnmarshaler = (*decodeBinary)(nil)
	_ json.Unmarshaler           = (*decodeJSON)(nil)
	_ xml.Unmarshaler            = (*decodeXML)(nil)
	_ io.Writer                  = (*bytes.Buffer)(nil)
	_ io.StringWriter            = (*bytes.Buffer)(nil)
)

func TestStringDecode(t *testing.T) {
	tests := []struct {
		name string
		dst  any
		text string
		want any
	}{
		{"string", new(string), "hello", ptr("hello")},
		{"bytes", new([]byte), "hello", ptr([]byte("hello"))},
		{"int", new(int), "-12", ptr(-12)},
		{"int8", new(int8), "-12", ptr(int8(-12))},
		{"int16", new(int16), "-12", ptr(int16(-12))},
		{"int32", new(int32), "-12", ptr(int32(-12))},
		{"int64", new(int64), "-12", ptr(int64(-12))},
		{"uint", new(uint), "12", ptr(uint(12))},
		{"uint8", new(uint8), "12", ptr(uint8(12))},
		{"uint16", new(uint16), "12", ptr(uint16(12))},
		{"uint32", new(uint32), "12", ptr(uint32(12))},
		{"uint64", new(uint64), "12", ptr(uint64(12))},
		{"float32", new(float32), "1.25", ptr(float32(1.25))},
		{"float64", new(float64), "1.25", ptr(float64(1.25))},
		{"complex64", new(complex64), "1+2i", ptr(complex64(1 + 2i))},
		{"complex128", new(complex128), "1+2i", ptr(complex128(1 + 2i))},
		{"bool", new(bool), "true", ptr(true)},
		{"duration", new(time.Duration), "2s", ptr(2 * time.Second)},
		{"time", new(time.Time), "2024-01-02T03:04:05Z", ptr(time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC))},
		{"text unmarshaler", new(decodeText), "hello", ptr(decodeText("hello"))},
		{"binary unmarshaler", new(decodeBinary), "hello", ptr(decodeBinary("hello"))},
		{"json unmarshaler", new(decodeJSON), `"hello"`, ptr(decodeJSON("hello"))},
		{"json struct", new(struct {
			Name string `json:"name"`
		}), `{"name":"Ada"}`, ptr(struct {
			Name string `json:"name"`
		}{Name: "Ada"})},
		{"json map", new(map[string]int), `{"n":2}`, ptr(map[string]int{"n": 2})},
		{"json array", new([2]int), `[1,2]`, ptr([2]int{1, 2})},
		{"json slice", new([]int), `[1,2]`, ptr([]int{1, 2})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := StringDecode(tt.dst, tt.text); err != nil {
				t.Fatalf("StringDecode() error = %v", err)
			}
			if !reflect.DeepEqual(tt.dst, tt.want) {
				t.Fatalf("StringDecode() = %#v, want %#v", tt.dst, tt.want)
			}
		})
	}

	t.Run("empty input is a no-op", func(t *testing.T) {
		value := 12
		if err := StringDecode(&value, ""); err != nil || value != 12 {
			t.Fatalf("StringDecode(empty) = %d, %v; want 12, nil", value, err)
		}
		if err := StringDecode(nil, ""); err != nil {
			t.Fatalf("StringDecode(nil, empty) error = %v", err)
		}
	})
	for _, tc := range []struct {
		name string
		dst  any
		text string
	}{
		{"non-pointer", 12, "x"},
		{"nil pointer", (*int)(nil), "1"},
		{"unsupported", new(chan int), "x"},
		{"invalid integer", new(int), "x"},
		{"invalid json", new(map[string]int), "{"},
	} {
		t.Run("error/"+tc.name, func(t *testing.T) {
			if err := StringDecode(tc.dst, tc.text); err == nil {
				t.Fatal("StringDecode() error = nil, want error")
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }

func TestStringDecodeUnmarshalInterfaces(t *testing.T) {
	t.Run("writer", func(t *testing.T) {
		var b bytes.Buffer
		if err := StringDecode(&b, "written"); err != nil || b.String() != "written" {
			t.Fatalf("StringDecode(writer) = %q, %v", b.String(), err)
		}
	})
	t.Run("json unmarshaler", func(t *testing.T) {
		var value decodeJSON
		if err := StringDecode(&value, `"hello"`); err != nil || value != "hello" {
			t.Fatalf("StringDecode(json) = %#v, %v", value, err)
		}
	})
	t.Run("xml unmarshaler", func(t *testing.T) {
		var value decodeXML
		if err := StringDecode(&value, `<root>Ada</root>`); err != nil || value != "Ada" {
			t.Fatalf("StringDecode(xml) = %#v, %v", value, err)
		}
	})
	t.Run("string writer only", func(t *testing.T) {
		var b strings.Builder
		if err := StringDecode(&b, "written"); err != nil || b.String() != "written" {
			t.Fatalf("StringDecode(string writer) = %q, %v", b.String(), err)
		}
	})
}

/*
goos: linux
goarch: amd64
pkg: go.osspkg.com/validate
cpu: 12th Gen Intel(R) Core(TM) i9-12900KF
Benchmark_ConvertFloat
Benchmark_ConvertFloat-24    	260549199	         4.410 ns/op	       8 B/op	       1 allocs/op
*/
func Benchmark_ConvertFloat(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			var f float64
			if err := StringDecode(&f, "3.141592653589793"); err != nil {
				b.Fatal(err)
			}
		}
	})
}
