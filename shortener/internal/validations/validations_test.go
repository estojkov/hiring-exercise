package validations

import (
	"testing"

	"github.com/go-playground/assert/v2"
)

var valid_res = "https://www.google.com"

func TestValidator_Validate(t *testing.T) {
	type args struct {
		raw string
	}
	tests := []struct {
		name    string
		args    args
		want    *string
		wantErr bool
	}{
		{
			name:    "valid",
			args:    args{raw: "https://www.google.com"},
			want:    &valid_res,
			wantErr: false,
		},
		{
			name:    "bad schema",
			args:    args{raw: "javascript://www.google.com"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "internal ip",
			args:    args{raw: "https://localhost:8080"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "loop",
			args:    args{raw: "https://localhost:5000"},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &Validator{}
			got, err := v.Validate(tt.args.raw)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil {
				assert.Equal(t, *tt.want, *got)
			}
		})
	}
}
