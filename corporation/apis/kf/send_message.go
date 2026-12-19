package kf

import (
	"bytes"
	"encoding/json"

	"github.com/fastwego/wxwork/corporation"
	"github.com/fastwego/wxwork/corporation/type/type_kf"
)

const (
	apiSendMessage = "/cgi-bin/kf/send_msg"
)

type KfMenu struct {
	HeadContent string
	List        []KfMenuItem
	TailContent string
}

type KfMenuItem struct {
	Click       *KfMenuClickItem
	View        *KfMenuViewItem
	Miniprogram *KfMenuMiniprogramItem
	Text        *KfMenuTextItem
}

type KfMenuClickItem struct {
	ID      string
	Content string
}

type KfMenuViewItem struct {
	URL     string
	Content string
}

type KfMenuMiniprogramItem struct {
	AppID    string
	PagePath string
	Content  string
}

type KfMenuTextItem struct {
	Content   string
	NoNewline int
}

func (item KfMenuItem) toMap() map[string]interface{} {
	switch {
	case item.Click != nil:
		return map[string]interface{}{
			"type": "click",
			"click": map[string]interface{}{
				"id":      item.Click.ID,
				"content": item.Click.Content,
			},
		}
	case item.View != nil:
		return map[string]interface{}{
			"type": "view",
			"view": map[string]interface{}{
				"url":     item.View.URL,
				"content": item.View.Content,
			},
		}
	case item.Miniprogram != nil:
		return map[string]interface{}{
			"type": "miniprogram",
			"miniprogram": map[string]interface{}{
				"appid":    item.Miniprogram.AppID,
				"pagepath": item.Miniprogram.PagePath,
				"content":  item.Miniprogram.Content,
			},
		}
	case item.Text != nil:
		return map[string]interface{}{
			"type": "text",
			"text": map[string]interface{}{
				"content":    item.Text.Content,
				"no_newline": item.Text.NoNewline,
			},
		}
	default:
		return nil
	}
}

func SendMessageText(ctx *corporation.App, toUser, openKfid string, content string) (*type_kf.SendMessageResp, error) {
	params := map[string]interface{}{
		"touser":    toUser,
		"open_kfid": openKfid,
		"msgtype":   "text",
		"text": map[string]interface{}{
			"content": content,
		},
	}
	return sendMessage(ctx, params)
}

func SendMessageMenu(ctx *corporation.App, toUser, openKfid string, menu *KfMenu) (*type_kf.SendMessageResp, error) {
	params := map[string]interface{}{
		"touser":    toUser,
		"open_kfid": openKfid,
	}
	for k, v := range menuMsgParams(menu) {
		params[k] = v
	}
	return sendMessage(ctx, params)
}

func menuMsgParams(menu *KfMenu) map[string]interface{} {
	list := make([]map[string]interface{}, 0, len(menu.List))
	for _, item := range menu.List {
		if m := item.toMap(); m != nil {
			list = append(list, m)
		}
	}
	msgmenu := map[string]interface{}{
		"list": list,
	}
	if menu.HeadContent != "" {
		msgmenu["head_content"] = menu.HeadContent
	}
	if menu.TailContent != "" {
		msgmenu["tail_content"] = menu.TailContent
	}
	return map[string]interface{}{
		"msgtype": "msgmenu",
		"msgmenu": msgmenu,
	}
}

func sendMessage(ctx *corporation.App, params map[string]interface{}) (*type_kf.SendMessageResp, error) {
	payload, _ := json.Marshal(params)
	data, err := ctx.Client.HTTPPost(apiSendMessage, bytes.NewReader(payload), "application/json;charset=utf-8")
	if err != nil {
		return nil, err
	}

	rsp := type_kf.SendMessageResp{}
	err = json.Unmarshal(data, &rsp)
	return &rsp, err
}
