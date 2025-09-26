package token

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		dto     CreateDto
		wantErr bool
	}{
		{
			name:    "valid url",
			dto:     CreateDto{Url: "http://example.com"},
			wantErr: false,
		},
		{
			name:    "invalid url - empty string",
			dto:     CreateDto{Url: ""},
			wantErr: true,
		},
		{
			name:    "invalid url - no scheme",
			dto:     CreateDto{Url: "example.com"},
			wantErr: true,
		},
		{
			name:    "invalid url - no host",
			dto:     CreateDto{Url: "http://"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.dto.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("CreateDto.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
