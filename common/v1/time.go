package commonv1

import "time"

func Now() *Time                 { return FromTime(time.Now()) }
func FromTime(t time.Time) *Time { return (&Time{}).Set(t) }

func (t *Time) Set(v time.Time) *Time {
	t.Seconds = v.Unix()
	t.Nanos = int32(v.Nanosecond())
	return t
}

func (t *Time) AsTime() time.Time { return time.Unix(t.GetSeconds(), int64(t.GetNanos())) }
