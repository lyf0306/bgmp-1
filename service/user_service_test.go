package service

import (
	"github.com/bgmp/config"
	"testing"
)

func init() {
	config.InitForTest()
}

func TestCode2Session(t *testing.T) {
	type args struct {
		code string
	}
	tests := []struct {
		name           string
		args           args
		wantOpenid     string
		wantSessionKey string
		wantErr        bool
	}{
		{
			name: "test1",
			args: args{
				code: "053rbr100vtD2P196f300RVY0i2rbr1o",
			},
			wantOpenid:     "",
			wantSessionKey: "",
			wantErr:        false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Code2Session(tt.args.code)
		})
	}
}
