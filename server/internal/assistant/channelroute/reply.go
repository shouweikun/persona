package channelroute

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strings"

	"github.com/nwverse/persona/server/internal/assistantwire"
	"github.com/nwverse/persona/server/internal/channel"
)

const ReplyTool = "channel_reply"

type Anchors map[string]assistantwire.ChannelAnchor

func anchorKey(machine, session string) string {
	return url.PathEscape(machine) + "/" + url.PathEscape(session)
}

func (anchors Anchors) Lookup(machine, session string) (assistantwire.ChannelAnchor, bool) {
	anchor := anchors[anchorKey(machine, session)]
	return anchor, machine != "" && session != "" && anchor.Contribution != "" && anchor.ReplyTo != ""
}

func (anchors Anchors) With(machine, session string, anchor assistantwire.ChannelAnchor) Anchors {
	key := anchorKey(machine, session)
	if machine == "" || session == "" || anchor.Contribution == "" || anchor.ReplyTo == "" || anchors[key].Sequence >= anchor.Sequence {
		return anchors
	}
	next := make(Anchors, len(anchors)+1)
	maps.Copy(next, anchors)
	next[key] = anchor
	return next
}

func (anchors Anchors) Without(contribution string) Anchors {
	next := maps.Clone(anchors)
	maps.DeleteFunc(next, func(_ string, anchor assistantwire.ChannelAnchor) bool { return anchor.Contribution == contribution })
	return next
}

func (anchors Anchors) SendReply(ctx context.Context, machine, session string, args []byte, send func(context.Context, string, string, string, string, string) error) (string, error) {
	text, ref, err := parseReply(args)
	if err != nil {
		return "", err
	}
	anchor, found := anchors.Lookup(machine, session)
	if !found {
		return "", errors.New("channel_reply requires a channel anchor in this conversation")
	}
	return "Channel reply sent.", send(ctx, anchor.Contribution, replyRef(anchor, ref), text, channel.OutAnswer, anchor.ReplyTo)
}

func parseReply(data []byte) (text, ref string, err error) {
	var input struct {
		Text string         `json:"text"`
		Ref  jsontext.Value `json:"ref"`
	}
	if err := jsonv2.Unmarshal(data, &input, jsonv2.RejectUnknownMembers(true)); err != nil {
		return "", "", errors.New("channel_reply accepts only text and an optional ref")
	}
	if strings.TrimSpace(input.Text) == "" {
		return "", "", errors.New("channel_reply requires non-empty text")
	}
	if input.Ref != nil {
		if err := jsonv2.Unmarshal(input.Ref, &ref); err != nil || strings.TrimSpace(ref) == "" {
			return "", "", errors.New("channel_reply ref must be non-empty")
		}
	}
	return input.Text, ref, nil
}

func replyRef(anchor assistantwire.ChannelAnchor, ref string) string {
	if ref == "" {
		return "channel-reply-" + rand.Text()
	}
	input := fmt.Appendf(nil, "%q:%q:%s", anchor.Contribution, anchor.ReplyTo, ref)
	return fmt.Sprintf("channel-reply-%x", sha256.Sum256(input))
}
