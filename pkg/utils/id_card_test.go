package utils

import "testing"

func TestCheckIDCard(t *testing.T) {
	tests := []struct {
		name    string
		idCard  string
		wantOK  bool
		wantMsg string
	}{
		{name: "empty", idCard: "", wantOK: true},
		{name: "spaces", idCard: "   ", wantOK: true},
		{name: "18 valid", idCard: "110101199001011234", wantOK: false}, // wrong checksum - use real valid
		{name: "18 valid real", idCard: "11010519491231002X", wantOK: true},
		{name: "15 valid", idCard: "110101900101123", wantOK: true},
		{name: "invalid length", idCard: "123456", wantOK: false, wantMsg: "身份证号长度应为15位或18位"},
		{name: "18 bad checksum", idCard: "110101199001011235", wantOK: false, wantMsg: "18位身份证号校验位不正确"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, msg := CheckIDCard(tt.idCard)
			if ok != tt.wantOK {
				t.Fatalf("CheckIDCard(%q) ok=%v want %v msg=%q", tt.idCard, ok, tt.wantOK, msg)
			}
			if !tt.wantOK && tt.wantMsg != "" && msg != tt.wantMsg {
				t.Fatalf("CheckIDCard(%q) msg=%q want %q", tt.idCard, msg, tt.wantMsg)
			}
		})
	}
}
