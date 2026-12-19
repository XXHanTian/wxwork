package kf

import (
	"bytes"
	"encoding/json"

	"github.com/fastwego/wxwork/corporation"
	"github.com/fastwego/wxwork/corporation/type/type_kf"
)

const (
	apiKfSendMessageOnEvent = "/cgi-bin/kf/send_msg_on_event"
)

func SendMessageOnEvent(ctx *corporation.App, payload []byte) ([]byte, error) {
	data, err := ctx.Client.HTTPPost(apiKfSendMessageOnEvent, bytes.NewReader(payload), "application/json;charset=utf-8")
	return data, err
}

func SendMessageOnEventMenu(ctx *corporation.App, code string, menu *KfMenu) (*type_kf.SendMessageResp, error) {
	params := map[string]interface{}{
		"code": code,
	}
	for k, v := range menuMsgParams(menu) {
		params[k] = v
	}
	payload, _ := json.Marshal(params)
	data, err := ctx.Client.HTTPPost(apiKfSendMessageOnEvent, bytes.NewReader(payload), "application/json;charset=utf-8")
	if err != nil {
		return nil, err
	}

	rsp := type_kf.SendMessageResp{}
	err = json.Unmarshal(data, &rsp)
	return &rsp, err
}
