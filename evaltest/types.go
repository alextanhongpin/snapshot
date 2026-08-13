package evaltest

import (
	"bytes"
	"strconv"
	"strings"
	"time"
)

type Duration time.Duration

func (d Duration) Duration() time.Duration {
	return time.Duration(d)
}

func (d Duration) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Quote(d.Duration().String())), nil
}
func (d *Duration) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	str := strings.Trim(string(b), `"`)
	if str == "" {
		*d = Duration(0)
		return nil
	}

	v, err := time.ParseDuration(str)
	if err != nil {
		return err
	}
	*d = Duration(v)
	return nil
}

func (d Duration) MarshalYAML() ([]byte, error) {
	return d.MarshalJSON()
}

func (d *Duration) UnmarshalYAML(b []byte) error {
	return d.UnmarshalJSON(b)
}
