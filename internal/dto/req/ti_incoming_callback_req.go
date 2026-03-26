package req

import (
	"fmt"
	"strconv"
	"strings"
)

// TiIncomingCallBackReq 来电推送回调请求（兼容第三方 number/null 混传）
type TiIncomingCallBackReq struct {
	CallID                 any `json:"callId"`
	Event                  any `json:"event"`
	UniqueID               any `json:"uniqueId"`
	EnterpriseID           any `json:"enterpriseId"`
	MainUniqueID           any `json:"mainUniqueId"`
	Hotline                any `json:"hotline"`
	Cno                    any `json:"cno"`
	BindTel                any `json:"bindTel"`
	CustomerNumber         any `json:"customerNumber"`
	CustomerNumberEncrypt  any `json:"customerNumberEncrypt"`
	CustomerNumberType     any `json:"customerNumberType"`
	CustomerAreaCode       any `json:"customerAreaCode"`
	CustomerNumberAreaCode any `json:"customerNumberAreaCode"`
	CallType               any `json:"callType"`
	NumberTrunk            any `json:"numberTrunk"`
	RingTime               any `json:"ringTime"`
	Qno                    any `json:"qno"`
	ConsulterCno           any `json:"consulterCno"`
	TransferCno            any `json:"transferCno"`
}

func IncomingValueToString(v any) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", v))
}

func IncomingValueToInt(v any) *int {
	s := IncomingValueToString(v)
	if s == "" {
		return nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	i := int(f)
	return &i
}

func IncomingValueToInt64(v any) *int64 {
	s := IncomingValueToString(v)
	if s == "" {
		return nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	i := int64(f)
	return &i
}

func (r TiIncomingCallBackReq) GetMainID() string {
	return IncomingValueToString(r.MainUniqueID)
}

func (r TiIncomingCallBackReq) GetNumberTrunk() string {
	return IncomingValueToString(r.NumberTrunk)
}

func (r TiIncomingCallBackReq) GetCustomerAreaCode() string {
	if v := IncomingValueToString(r.CustomerAreaCode); v != "" {
		return v
	}
	return IncomingValueToString(r.CustomerNumberAreaCode)
}
