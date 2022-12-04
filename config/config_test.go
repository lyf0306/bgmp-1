package config

import "testing"

func init() {
	InitForTest()
}

func TestGetSecret(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "",
			want: "Rtx8BPKOEF2mB6mGVKENIPWYQS3JOEYijxR42qRgq0iBb5",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetSecret(); got != tt.want {
				t.Errorf("GetSecret() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetAppId(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "",
			want: "wx6ac91e169bfeb7da",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetAppId(); got != tt.want {
				t.Errorf("GetAppId() = %v, want %v", got, tt.want)
			}
		})
	}
}
