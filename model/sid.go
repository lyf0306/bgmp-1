package model

import (
	"errors"
	"strconv"
	"strings"
)

type Sid int64

func (id *Sid) UnmarshalJSON(data []byte) error {
	raw := strings.Trim(string(data), "\"")
	i, err := ParseSid(raw)
	*id = i
	return err
}

func ParseSid(sid string) (id Sid, err error) {
	if sid == "" {
		id = 0
		return
	}
	if len(sid) < 10 {
		err = errors.New("sid is invalid")
		return
	}
	i, err := strconv.ParseInt(sid, 36, 64)
	return Sid(i), err
}

func (id *Sid) String() string {
	if *id == 0 {
		return ""
	}
	a := strconv.FormatInt(int64(*id), 36)
	if len(a) < 10 {
		return ""
	}
	return a
}
