# Layer 235 schema review

Source: official Telegram Desktop commit
`38dc2f5bb8ddbf4ff94bbbab86147df1b642a581`. Layer 235 never shipped in a
stable tdesktop tag (the stable line went from 234 in `v7.4.7` to 236 in
`v7.5.0`), so this is the last tdesktop commit on Layer 235. `manifest.json`
locks the Git blob `067dfb1d894e8975b604da1495e24cb3ccb367f4` and normalized
SHA-256 `01fecf7edd1d863bd590d77e9c549cf705c41ebfd8082916d7825abb79e40db7`.
Imported with `cmd/layerimport`. No client
patch is part of the schema import.

Layers 234–237 were imported together; canonical is 237 and 235 is an exact
historical profile. Budgets are in [LAYER237_REVIEW.md](LAYER237_REVIEW.md).

## Changed definitions

| Definition | Layer 234 | Layer 235 |
|---|---|---|
| `dialog` | `#fc89f7f3` | same ID, adds `spam:flags.7?true` |
| `peerSettings` | `#2441c84b` | same ID, adds `spam:flags.21?true` |
| `starGift` | `#313a9547` | same ID, adds `new:flags.14?true` |
| `userFull` | `#b90c2afd` | `#12c774ad`, adds `bot_profile_widget:flags2.28?BotProfileWidget` |
| `inputMessageReadMetric` | `#402b4495` | `#ea8fc40d`, adds optional recommendation fields |
| `channels.joinChannel` | `#7f6a1e22` | `#416cb50c`, gains `flags:#` and `for_news:flags.0?true` |

New definitions:

- the news feed: `feedPosition`, `feed.feedMessages`,
  `feed.feedMessagesNotModified`, `feedItem*`, `feed.forYouFeed`, interest
  categories, `inputFeedEvent` and the `feed.getFeed`, `feed.readFeed`,
  `feed.getForYou`, `feed.getInterestCategories`,
  `feed.setInterestCategories`, `feed.likePost`, `feed.dislikePost` methods;
- bot profile widgets: `botProfileWidget`, `bots.getProfileWidgetQueryAnswer`,
  `bots.editProfileWidgetData`, `bots.editProfileWidgetChatData`,
  `bots.getProfileWidgetPublicData`;
- `channels.editChannelNews`, `bots.setBotSettings`,
  `messages.reportFeedEvents`, `messages.reportNotSpam`,
  `messages.getVoipModels`, `voipModel`, `payments.getResaleStarGiftsMerged`;
- updates `updateBotProfileWidget`, `updateBotProfileWidgetData`,
  `updateBotProfileWidgetQuery` and `updateReadFeed`.

## Compatibility decisions

42 new policy entries: four updates for each of the ten profiles 225–234, plus
the two Layer 225 joinChannel result adapters re-keyed to the new canonical
wire.

| Scenario | Decision |
|---|---|
| `channels.joinChannel` for 225 | The existing `layerAdaptChatInviteJoinResultToUpdates` / `layerAdaptUpdatesToChatInviteJoinResult` adapters are re-keyed to canonical `#416cb50c`; the two old keys were stale and are gone. |
| `channels.joinChannel.for_news` from 225–234 | Not present in the historical request: decodes as `false`. |
| `updateBotProfileWidgetQuery` for 225–234 | **`reject`.** It carries the same `WidgetQueryType` as the Layer 233 `updateBotWidgetQuery`, wallet sign requests and sent transactions included, so it follows that decision: wallet events are never dropped silently. This is a deliberate difference from iamxvbaba/td, which drops it. |
| `updateBotProfileWidget`, `updateBotProfileWidgetData` for 225–234 | `drop`. Widget display data, no pts. |
| `updateReadFeed` for 225–234 | `drop`. No pts; a historical client has no feed to mark as read. |
| New optional fields (`dialog.spam`, `peerSettings.spam`, `starGift.new`, `userFull.bot_profile_widget`, read-metric recommendation fields) for 225–234 | Drop (generic optional-field default). |
| New definitions in 225–234 | Unavailable (generic default). |

## Tests

`tlprofile/layer237_test.go`: historical `channels.joinChannel` decodes for
225 (`#24b524c5`) and 226–234 (`#7f6a1e22`) without `for_news`;
`updateBotProfileWidgetQuery` is rejected for 225–234 (bare and inside
`Updates`) and `updateReadFeed` is dropped. `tlprofile/layer234_236_test.go`:
`channels.joinChannel` is written with the profile's own ID and
`messages.reportNotSpam` is unavailable to 234.
`tlprofile/scan_test.go` now builds the Layer 225 joinChannel body without the
canonical flags word.
