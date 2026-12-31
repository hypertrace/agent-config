package main

import (
	"strings"
	"testing"

	"github.com/tallstoat/pbparser"
)

func TestToEnvFormatSuccess(t *testing.T) {
	if want, have := "MY_VAR", toEnvFormat("myVar"); want != have {
		t.Errorf("Unexpected env format, want %q, have %q", want, have)
	}
}

func TestToFieldDescriptionSuccess(t *testing.T) {
	if want, have := "Does something else", toFieldDescription(
		"something",
		"something does something else",
	); want != have {
		t.Errorf("Unexpected env format, want %q, have %q", want, have)
	}
}

func TestWriteRowsIncludesReporterEnum(t *testing.T) {
	const proto = `syntax = "proto3";
message Agent {
    Reporting reporting = 1;
}
message Reporting {
    // reporter type for traces.
    TraceReporterType trace_reporter_type = 1;
}
enum TraceReporterType {
    UNSPECIFIED = 0;
    ZIPKIN = 1;
    OTLP = 2;
}`
	pf, err := pbparser.Parse(strings.NewReader(proto), nil)
	if err != nil {
		t.Fatal(err)
	}
	allTypes, roots, enums := getTypes(pf)
	var output strings.Builder
	if err := writeRows(&output, roots["Agent"], allTypes, enums, "HT_"); err != nil {
		t.Fatal(err)
	}
	want := "| HT_REPORTING_TRACE_REPORTER_TYPE | Reporter type for traces. Accepted values: `UNSPECIFIED`, `ZIPKIN`, `OTLP`. |\n"
	if got := output.String(); got != want {
		t.Errorf("unexpected generated row:\nwant: %q\ngot:  %q", want, got)
	}
}

func TestWriteRowsIncludesUndocumentedEnum(t *testing.T) {
	const proto = `syntax = "proto3";
message Config {
    CompressionType compression_type = 1;
}
enum CompressionType {
    COMPRESSION_TYPE_UNSPECIFIED = 0;
    COMPRESSION_TYPE_GZIP = 1;
}`
	pf, err := pbparser.Parse(strings.NewReader(proto), nil)
	if err != nil {
		t.Fatal(err)
	}
	allTypes, roots, enums := getTypes(pf)
	var output strings.Builder
	if err := writeRows(&output, roots["Config"], allTypes, enums, "CUSTOM_"); err != nil {
		t.Fatal(err)
	}
	want := "| CUSTOM_COMPRESSION_TYPE | Accepted values: `COMPRESSION_TYPE_UNSPECIFIED`, `COMPRESSION_TYPE_GZIP`. |\n"
	if got := output.String(); got != want {
		t.Errorf("unexpected generated row:\nwant: %q\ngot:  %q", want, got)
	}
}
