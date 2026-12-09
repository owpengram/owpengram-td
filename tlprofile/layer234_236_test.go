package tlprofile

import (
	"encoding/binary"
	"testing"

	"github.com/owpengram/owpengram-td/bin"
	"github.com/owpengram/owpengram-td/tg"
)

// Retagged constructors are written with the ID of the profile that
// receives them.
func TestLayer234To236RetaggedWireIDs(t *testing.T) {
	for _, c := range []struct {
		name   string
		object bin.Object
		ids    map[Profile]uint32
	}{
		{"peerSettings", &tg.PeerSettings{}, map[Profile]uint32{
			Profile233: 0xf47741f7, Profile234: 0x2441c84b, Profile237: 0x2441c84b,
		}},
		{"messages.sponsoredMessages", &tg.MessagesSponsoredMessages{}, map[Profile]uint32{
			Profile235: 0xffda656d, Profile236: 0x9aa4ce9f, Profile237: 0x9aa4ce9f,
		}},
		{"channels.joinChannel", &tg.ChannelsJoinChannelRequest{Channel: &tg.InputChannelEmpty{}}, map[Profile]uint32{
			Profile226: 0x7f6a1e22, Profile234: 0x7f6a1e22, Profile235: 0x416cb50c, Profile237: 0x416cb50c,
		}},
	} {
		for profile, want := range c.ids {
			wire := layer232Encode(t, profile, c.object)
			if got := binary.LittleEndian.Uint32(wire); got != want {
				t.Fatalf("%d %s wire ID = %#x, want %#x", profile, c.name, got, want)
			}
		}
	}
}

// Requests added in 234-236 are unavailable to the profiles before them.
func TestLayer234To236NewRequestsUnavailableBefore(t *testing.T) {
	for _, c := range []struct {
		request bin.Object
		since   Profile
	}{
		{&tg.MessagesGetTranscriptionModelsRequest{}, Profile234},
		{&tg.MessagesReportNotSpamRequest{Peer: &tg.InputPeerEmpty{}}, Profile235},
		{&tg.FeedGetSponsoredMessagesRequest{}, Profile236},
		{&tg.WalletGetStakingInfoRequest{}, Profile236},
	} {
		for profile := c.since; profile <= ProfileCanonical; profile++ {
			layer232Encode(t, profile, c.request)
		}
		assert230EncodeRejected(t, c.since-1, c.request)
	}
}
