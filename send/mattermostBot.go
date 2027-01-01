package send

import (
	"fmt"
	"strings"

	"github.com/samber/lo"
)

func init() {
	registered["mattermostBot"] = func(conf map[string]string) sender {
		return &mattermostBot{conf: conf}
	}
}

type mattermostBot struct {
	conf map[string]string
}

// send mattermost incoming webhook message (supports self-hosted Mattermost)
//
//	https://developers.mattermost.com/integrate/webhooks/incoming/
func (m *mattermostBot) send(msg *message) error {
	payload := make(map[string]any)
	if m.conf["channel"] != "" {
		payload["channel"] = m.conf["channel"]
	}
	if m.conf["username"] != "" {
		payload["username"] = m.conf["username"]
	}
	if m.conf["icon_url"] != "" {
		payload["icon_url"] = m.conf["icon_url"]
	}

	if msg.Simple {
		switch msg.MsgType {
		case simpleText, simpleMarkdown:
			text := msg.Content
			if msg.Title != "" {
				if msg.MsgType == simpleMarkdown {
					text = fmt.Sprintf("#### %s\n%s", msg.Title, text)
				} else {
					text = fmt.Sprintf("%s\n%s", msg.Title, text)
				}
			}
			if len(msg.Ats) > 0 {
				mentions := strings.Join(lo.Map(msg.Ats, func(s string, _ int) string {
					if strings.HasPrefix(s, "@") {
						return s
					}
					return "@" + s
				}), " ")
				text = fmt.Sprintf("%s\n%s", text, mentions)
			}
			payload["text"] = text
		default:
			return fmt.Errorf("sender type %s does not support simple type %s", m.conf["type"], msg.MsgType)
		}
	} else {
		payload = lo.Assign(payload, msg.ContentMap)
	}

	payload = lo.Assign(payload, msg.ExtraMap)

	resp, err := rc.SetPreRequestHook(RecordHttpReq(msg)).R().
		SetBody(payload).
		Post(m.conf["url"])

	RecordResp(msg, err, resp)

	if err != nil {
		return err
	}
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return fmt.Errorf("send to mattermost bot failed httpcode=%v resp=%s", resp.StatusCode(), strings.TrimSpace(string(resp.Body())))
	}
	return nil
}

func (m *mattermostBot) getConf() map[string]string {
	return m.conf
}
