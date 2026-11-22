package commonv1

import (
	"encoding/binary"
	"uuid"
)

func NewUUID() *UUID {
	v := uuid.NewV7()
	id := new(UUID)
	id.FromUUID(v)
	return id
}

func (u *UUID) FromUUID(v uuid.UUID) {
	u.Hi = binary.BigEndian.Uint64(v[:8])
	u.Lo = binary.BigEndian.Uint64(v[8:])
}

func FromString(s string) *UUID {
	v, err := uuid.Parse(s)
	if err != nil {
		return nil
	}
	u := new(UUID)
	u.FromUUID(v)
	return u
}

func UUIDString(u *UUID) string {
	var v uuid.UUID
	binary.BigEndian.PutUint64(v[:8], u.Hi)
	binary.BigEndian.PutUint64(v[8:], u.Lo)
	return v.String()
}
