package req

import "strings"

// TiIncomingCallBackReq 来电推送回调请求（仅保留指定字段）
type TiIncomingCallBackReq struct {
	EnterpriseID           string `json:"enterpriseId"`
	MainUniqueID           string `json:"mainUniqueId"`
	Hotline                string `json:"hotline"`
	Cno                    string `json:"cno"`
	BindTel                string `json:"bindTel"`
	CustomerNumber         string `json:"customerNumber"`
	CustomerNumberEncrypt  string `json:"customerNumberEncrypt"`
	CustomerNumberType     string `json:"customerNumberType"`
	CustomerNumberAreaCode string `json:"customerNumberAreaCode"`
	CallType               string `json:"callType"`
	NumberTrunk            string `json:"numberTrunk"`
	RingTime               string `json:"ringTime"`
	Qno                    string `json:"qno"`
	ConsulterCno           string `json:"consulterCno"`
	TransferCno            string `json:"transferCno"`
}

func (r TiIncomingCallBackReq) GetMainID() string {
	return strings.TrimSpace(r.MainUniqueID)
}

func (r TiIncomingCallBackReq) GetNumberTrunk() string {
	return strings.TrimSpace(r.NumberTrunk)
}
