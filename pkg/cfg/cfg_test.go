package cfg

import "testing"

func Test_cfg(t *testing.T) {
	c, err := Load("./testdata/cfg.yaml")
	if err != nil {
		t.Fatal(err)
	}

	v, ok := c.Get("listen", "application/user")
	if !ok {
		t.Fatal("configuration key not found")
	}

	if v != ":80" {
		t.Errorf("Get() = %v, want %q", v, ":80")
	}
}
