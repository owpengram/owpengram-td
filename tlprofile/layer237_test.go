package tlprofile

import (
	"bytes"
	"testing"

	"github.com/owpengram/owpengram-td/bin"
	"github.com/owpengram/owpengram-td/tg"
)

func TestLayer237CanonicalProfile(t *testing.T) {
	if tg.Layer != 237 || ProfileCanonical != Profile237 {
		t.Fatalf("canonical Layer = tg:%d profile:%d, want 237", tg.Layer, ProfileCanonical)
	}
	for _, profile := range []Profile{Profile234, Profile235, Profile236} {
		if profile >= ProfileCanonical {
			t.Fatalf("profile %d is not historical", profile)
		}
	}
	for name, got := range map[string]uint32{
		"feed.feedMessages":            tg.FeedFeedMessagesTypeID,
		"feed.feedMessagesNotModified": tg.FeedFeedMessagesNotModifiedTypeID,
		"channels.joinChannel":         tg.ChannelsJoinChannelRequestTypeID,
	} {
		want := map[string]uint32{
			"feed.feedMessages":            0xb5704d14,
			"feed.feedMessagesNotModified": 0xc7a196e2,
			"channels.joinChannel":         0x416cb50c,
		}[name]
		if got != want {
			t.Fatalf("%s wire ID = %#x, want %#x", name, got, want)
		}
	}
}

// Updates that carry wallet sign requests or account security state never
// reach a profile that cannot represent them.
func TestLayer237SecurityUpdatesRejectedForHistoricalProfiles(t *testing.T) {
	cases := []struct {
		update tg.UpdateClass
		since  Profile
	}{
		{&tg.UpdateSimBindState{State: tg.AccountSimBindState{Bound: true}}, Profile237},
		{&tg.UpdateBotProfileWidgetQuery{QueryID: 1, QueryType: &tg.WidgetQueryTypeData{}, UserID: 2}, Profile235},
	}
	for _, c := range cases {
		var current bin.Buffer
		if err := EncodeObject(ProfileCanonical, c.update, &current); err != nil {
			t.Fatalf("canonical %T: %v", c.update, err)
		}
		for profile := Profile225; profile < c.since; profile++ {
			assert230EncodeRejected(t, profile, c.update)
			assert230EncodeRejected(t, profile, &tg.Updates{Updates: []tg.UpdateClass{c.update}})
		}
	}
}

// Feed settings and feed read updates have no pts: historical profiles that
// cannot represent them simply do not receive them.
func TestLayer237FeedUpdatesDroppedForHistoricalProfiles(t *testing.T) {
	cases := []struct {
		update tg.UpdateClass
		since  Profile
	}{
		{&tg.UpdateForYouSettings{Settings: tg.FeedSettings{FilterIDs: []int{1}}}, Profile237},
		{&tg.UpdateReadFeed{FilterID: 1, MaxPosition: tg.FeedPosition{Date: 1, Peer: &tg.PeerUser{UserID: 1}, ID: 1}}, Profile235},
	}
	for _, c := range cases {
		for profile := Profile225; profile < c.since; profile++ {
			got := layer232RoundTrip(t, profile, &tg.Updates{Updates: []tg.UpdateClass{c.update}})
			updates, ok := got.(*tg.Updates)
			if !ok {
				t.Fatalf("%d decoded %T, want *tg.Updates", profile, got)
			}
			if len(updates.Updates) != 0 {
				t.Fatalf("%d kept %T: %+v", profile, c.update, updates.Updates)
			}
		}
		got := layer232RoundTrip(t, ProfileCanonical, &tg.Updates{Updates: []tg.UpdateClass{c.update}})
		if updates := got.(*tg.Updates); len(updates.Updates) != 1 {
			t.Fatalf("canonical lost %T", c.update)
		}
	}
}

// A Layer 235/236 feed answer has no settings; it decodes with empty ones.
func TestLayer237HistoricalFeedMessagesDefaultSettings(t *testing.T) {
	// feed.feedMessages#dcf754b9 flags:# ... messages:Vector<Message> chats:Vector<Chat> users:Vector<User>
	var full bin.Buffer
	full.PutID(0xdcf754b9)
	full.PutInt(0)
	for i := 0; i < 3; i++ {
		full.PutVectorHeader(0)
	}
	// feed.feedMessagesNotModified#db1a3503
	var notModified bin.Buffer
	notModified.PutID(0xdb1a3503)

	for _, profile := range []Profile{Profile235, Profile236} {
		got, err := DecodeObject(profile, &bin.Buffer{Buf: append([]byte(nil), full.Buf...)}, Limits{})
		if err != nil {
			t.Fatalf("%d decode feed.feedMessages: %v", profile, err)
		}
		messages, ok := got.(*tg.FeedFeedMessages)
		if !ok {
			t.Fatalf("%d decoded %T, want *tg.FeedFeedMessages", profile, got)
		}
		if messages.Settings.ExcludeArchive || messages.Settings.OpenAdded || len(messages.Settings.FilterIDs) != 0 {
			t.Fatalf("%d settings = %+v, want empty", profile, messages.Settings)
		}
		got, err = DecodeObject(profile, &bin.Buffer{Buf: append([]byte(nil), notModified.Buf...)}, Limits{})
		if err != nil {
			t.Fatalf("%d decode feed.feedMessagesNotModified: %v", profile, err)
		}
		if _, ok := got.(*tg.FeedFeedMessagesNotModified); !ok {
			t.Fatalf("%d decoded %T, want *tg.FeedFeedMessagesNotModified", profile, got)
		}
		// The canonical answer is written in the historical shape.
		wire := layer232Encode(t, profile, &tg.FeedFeedMessages{Settings: tg.FeedSettings{OpenAdded: true, FilterIDs: []int{7}}})
		if !bytes.Equal(wire, full.Buf) {
			t.Fatalf("%d encoded % x, want % x", profile, wire, full.Buf)
		}
	}
}

func TestLayer237HistoricalJoinChannelDecodes(t *testing.T) {
	// channels.joinChannel#24b524c5 channel:InputChannel (225) and
	// channels.joinChannel#7f6a1e22 channel:InputChannel (226-234).
	for profile := Profile225; profile < Profile235; profile++ {
		var wire bin.Buffer
		if profile == Profile225 {
			wire.PutID(0x24b524c5)
		} else {
			wire.PutID(0x7f6a1e22)
		}
		wire.PutID(tg.InputChannelEmptyTypeID)
		got, err := DecodeObject(profile, &bin.Buffer{Buf: append([]byte(nil), wire.Buf...)}, Limits{})
		if err != nil {
			t.Fatalf("%d decode historical joinChannel: %v", profile, err)
		}
		request, ok := got.(*tg.ChannelsJoinChannelRequest)
		if !ok {
			t.Fatalf("%d decoded %T, want *tg.ChannelsJoinChannelRequest", profile, got)
		}
		if request.ForNews {
			t.Fatalf("%d decoded for_news on a historical join", profile)
		}
	}
}

// Layer 237 adds sim_bind_primary to authorization under the same ID; older
// profiles drop the flag.
func TestLayer237AuthorizationSimBindFlagDropped(t *testing.T) {
	base := tg.Authorization{Hash: 1, DeviceModel: "d", Platform: "p", SystemVersion: "s", AppName: "a", AppVersion: "v", IP: "i", Country: "c", Region: "r"}
	with := base
	with.SimBindPrimary = true
	for profile := Profile225; profile < ProfileCanonical; profile++ {
		if !bytes.Equal(layer232Encode(t, profile, &with), layer232Encode(t, profile, &base)) {
			t.Fatalf("%d keeps sim_bind_primary", profile)
		}
	}
	if bytes.Equal(layer232Encode(t, ProfileCanonical, &with), layer232Encode(t, ProfileCanonical, &base)) {
		t.Fatal("canonical lost sim_bind_primary")
	}
}
