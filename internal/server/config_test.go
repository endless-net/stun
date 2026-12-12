package server

import (
	"reflect"
	"testing"
)

func TestConfig(t *testing.T) {
	t.Setenv("ENDLESSNET_STUN_LISTEN", "127.0.0.1:3478")
	t.Setenv("ENDLESSNET_STUN_HTTP_LISTEN", "127.0.0.1:8080")
	t.Setenv("ENDLESSNET_STUN_OTEL_ENDPOINT", "")
	c, err := Parse([]string{"--listen", "[::1]:3478", "--check-config"})
	if err != nil || c.Listen != "[::1]:3478" || !c.Check {
		t.Fatal(c, err)
	}
	if _, err := Parse([]string{"--listen", "127.0.0.1:1,[::1]:1,127.0.0.2:1,[::2]:1"}); err != nil {
		t.Fatal(err)
	}
	for _, level := range []string{"debug", "info", "warn", "error"} {
		c, err := Parse([]string{"--log-level", level})
		if err != nil || c.LogLevel != level {
			t.Fatal("logging config", c, err)
		}
	}
	t.Setenv("ENDLESSNET_STUN_LOG_LEVEL", "warn")
	if c, err := Parse([]string{"--log-level", "error"}); err != nil || c.LogLevel != "error" {
		t.Fatal("logging flag precedence", c, err)
	}
	for _, args := range [][]string{
		{"--listen", ""}, {"--listen", "localhost:3478"}, {"--listen", "127.0.0.1:0"},
		{"--listen", "127.0.0.1:1,127.0.0.1:1"}, {"--listen", "127.0.0.1:1,[::1]:1,127.0.0.2:1,[::2]:1,[::3]:1"},
		{"--http-listen", "127.0.0.1:0"}, {"--http-listen", "[::1%eth0]:8080"}, {"--http-listen", "[::ffff:127.0.0.1]:8080"},
		{"--http-listen", "0.0.0.0:8080"}, {"--http-listen", "localhost:8080"}, {"--listen", "[::ffff:127.0.0.1]:3478"},
		{"--otel-endpoint", "http://user:secret@example.org"}, {"--otel-endpoint", "ftp://example.org"}, {"--otel-endpoint", "http://example.org?secret=1"},
		{"--unknown"}, {"trailing"},
		{"--log-level", "verbose"}, {"--log-format", "json"}, {"--log-format", "text"},
	} {
		if _, err := Parse(args); err == nil {
			t.Fatal("accepted", args)
		}
	}
	t.Setenv("ENDLESSNET_STUN_LISTEN", "")
	if _, err := Parse([]string{"--version"}); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultConfigurationAndExplicitOverrides(t *testing.T) {
	typ := reflect.TypeFor[Config]()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if key := field.Tag.Get("env"); key != "" {
			if _, ok := field.Tag.Lookup("envDefault"); !ok {
				t.Fatal("missing default", field.Name)
			}
			t.Setenv(key, "")
		}
	}
	c, err := Parse(nil)
	if err != nil || c.Listen != "127.0.0.1:3478" || c.HTTP != "127.0.0.1:8080" || c.Endpoint != "" {
		t.Fatal(c, err)
	}
	t.Setenv("ENDLESSNET_STUN_LISTEN", "[::1]:3478")
	c, err = Parse(nil)
	if err != nil || c.Listen != "[::1]:3478" {
		t.Fatal(c, err)
	}
	if _, err := Parse([]string{"--listen", "127.0.0.1:0"}); err == nil {
		t.Fatal("invalid override fell back to default")
	}
}
