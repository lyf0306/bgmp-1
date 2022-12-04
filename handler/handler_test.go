package handler

import (
	"reflect"
	"testing"
)

func Test_parse(t *testing.T) {
	type Test struct {
		Number  int    `json:"number"`
		Str     string `json:"str"`
		Boolean bool   `json:"boolean"`
		Null    *struct {
			Name string `json:"name"`
		} `json:"null"`
		Obj struct {
			Name string `json:"name"`
		} `json:"obj"`
		List []struct {
			Name string `json:"name"`
		} `json:"list"`
	}

	type args struct {
		body  []byte
		param reflect.Type
	}
	tests := []struct {
		name    string
		args    args
		want    reflect.Value
		wantErr bool
	}{
		{
			name: "1",
			args: args{
				body: []byte(`{
    "number": 10,
    "str": "Hello",
    "boolean": true,
    "null": null,
    "obj": {
        "name": "bob"
    },
    "list": [
        {
            "name": "bob"
        }
    ]
}`),
				param: reflect.TypeOf(Test{}),
			},
			want: reflect.ValueOf(&Test{
				Number:  10,
				Str:     "Hello",
				Boolean: true,
				Null:    nil,
				Obj: struct {
					Name string `json:"name"`
				}{
					Name: "bob",
				},
				List: []struct {
					Name string `json:"name"`
				}{
					{
						Name: "bob",
					},
				},
			}),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parse(tt.args.body, tt.args.param)
			if (err != nil) != tt.wantErr {
				t.Errorf("parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got.Interface(), tt.want.Interface()) {
				t.Errorf("parse() got = %v, want %v", got, tt.want)
			}
		})
	}
}
