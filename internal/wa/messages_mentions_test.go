package wa

import (
	"testing"

	waProto "go.mau.fi/whatsmeow/binary/proto"
	"google.golang.org/protobuf/proto"
)

// A tag is a mention in ContextInfo, not just «@digits» in the text: consumers
// (Cofoundy's session waker) need it to know a message tags this account.
func TestParseMessageKeepsMentionedJIDs(t *testing.T) {
	m := &waProto.Message{
		ExtendedTextMessage: &waProto.ExtendedTextMessage{
			Text: proto.String("@51973129804 arregla el formulario y tagéanos"),
			ContextInfo: &waProto.ContextInfo{
				MentionedJID: []string{"51973129804@s.whatsapp.net", "51942134569@s.whatsapp.net"},
			},
		},
	}
	for name, pm := range map[string]ParsedMessage{
		"live":    ParseLiveMessage(liveEvent(m)),
		"history": ParseHistoryMessage("120363000000000000@g.us", historyMessage(m)),
	} {
		if len(pm.MentionedJIDs) != 2 || pm.MentionedJIDs[0] != "51973129804@s.whatsapp.net" {
			t.Fatalf("%s: MentionedJIDs = %v", name, pm.MentionedJIDs)
		}
	}
}

func TestParseMessageWithoutMentionsLeavesNil(t *testing.T) {
	pm := ParseLiveMessage(liveEvent(&waProto.Message{Conversation: proto.String("hola")}))
	if pm.MentionedJIDs != nil {
		t.Fatalf("MentionedJIDs = %v, want nil", pm.MentionedJIDs)
	}
}
