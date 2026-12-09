# Layer 237 schema review

Source: official Telegram Desktop `v7.5.2` (stable, `AppBetaVersion = false`,
released 2026-12-08), commit `1044202c31`. `manifest.json` locks the Git blob
`ccd931442cfd1e79ec3b2130a189f33163f94dbd` and normalized SHA-256
`8d4e3e6ff6ab3c1ff76673d61b8c8d7070d99b62400c0d72a3954a742cdcdf63`.
Imported with `cmd/layerimport -canonical`. No client patch is part of the
schema import.

Layers 234, 235 and 236 were imported in the same change (see
[LAYER234_REVIEW.md](LAYER234_REVIEW.md), [LAYER235_REVIEW.md](LAYER235_REVIEW.md),
[LAYER236_REVIEW.md](LAYER236_REVIEW.md)). Canonical moves from 233 to 237;
exact profiles 225–236 remain. The 234–236 schema files are byte-identical to
the ones in iamxvbaba/td v1.11.0; the policy decisions were reviewed here and
differ in one place (`updateBotProfileWidgetQuery`, see the 235 review).

Relative to Layer 236 the schema adds 27 definitions and changes four.

## Changed definitions

| Definition | Layer 236 | Layer 237 |
|---|---|---|
| `authorization` | `#ad01d61d` | same ID, adds `sim_bind_primary:flags.6?true` |
| `feed.feedMessages` | `#dcf754b9` | `#b5704d14`, adds **required** `settings:FeedSettings` |
| `feed.feedMessagesNotModified` | `#db1a3503` | `#c7a196e2`, adds **required** `settings:FeedSettings` |
| `feed.getFeed` | `#7e76d7d3` | `#9be28f71`, adds `settings:flags.4?FeedSourcesSettings` |

New definitions:

- SIM binding: `inputSimInfo`, `inputSimBindDiagnosticSubscription`,
  `inputSimBindDiagnosticEvent`, `account.simBindState`,
  `account.simBindChallenge` and the methods `account.requestSimBind`,
  `account.confirmSimBind`, `account.requestSimBindOutbound`,
  `account.confirmSimBindOutbound`, `account.getSimBindState`,
  `account.reportSimState`, `account.reportSimBindDiagnostics`;
- feed settings: `feedSettings`, `feedSourcesSettings`, `inputFeedPost`,
  `inputFeedPostText`, `feed.hiddenChannel`, `feed.hiddenChannels` and the
  methods `feed.getSettings`, `feed.setSelectedTab`, `feed.setExpandedView`,
  `feed.setForYouSettings`, `feed.translatePosts`, `feed.getHiddenChannels`,
  `feed.setChannelHidden`;
- updates `updateSimBindState#c5adbac5 state:account.SimBindState` and
  `updateForYouSettings#b61725ae settings:FeedSettings`.

The MTProto service schema is unchanged.

## Compatibility decisions

28 new policy entries.

| Scenario | Decision |
|---|---|
| `updateSimBindState` for 225–236 | **`reject`.** It is account security state (bound, required, restricted until). Dropping it would hide a restriction from the client, so like the wallet and session updates it is never dropped silently; a server must not send it to historical profiles. |
| `updateForYouSettings` for 225–236 | `drop`. Feed display settings, no pts; no historical client has these settings to update. |
| `feed.feedMessages`, `feed.feedMessagesNotModified` from 235/236 | `default`: the missing required `settings` becomes empty `FeedSettings`, which is exactly what those clients had. Towards 235/236 the settings are left out and the historical ID is written. |
| `authorization.sim_bind_primary` for 225–236 | Drop (generic optional-field default). A display flag in the session list; the same ID is kept. |
| `feed.getFeed.settings` from 235/236 | Absent in the historical request, so it decodes as unset. |
| New SIM binding and feed settings definitions in 225–236 | Unavailable (generic default). |

## Policy

`policy.json` is produced by `TestRealLayerPolicy` from the rules in
`gen/layer_real_policy_test.go` (`UPDATE_LAYER_POLICY=1`). For 234–237 it went
from 305 to 373 entries: 303 retained, 2 Layer 225 joinChannel adapters
re-keyed, 68 new (40 for 235, 28 for 237; 234 and 236 add none). Zero stale or
unresolved entries.

## Locked budgets

Re-measured for thirteen profiles (225–237); every change follows from the
new layers.

| Budget | Layer 233 | Layer 237 |
|---|---|---|
| Conversion plan: new-only / field-projection / update-projection / required | 1181 / 280 / 93 / 24 | 2220 / 646 / 157 / 28 |
| Conversion plan: old-only / incompatible / result / discard | 73 / 38 / 8 / 2 | unchanged |
| Unresolved obligations (policy template) | 238 | 306 |
| Static model: families / rewrites / unavailable / body obligations / result obligations | 743 / 2888 / 1181 / 266 / 4 | 855 / 3260 / 2220 / 502 / 4 |
| Semantic diff: signature / same-ID / result-only / old-only | 62 / 14 / 4 / 18 | 89 / 21 / 3 / 18 |
| Layer 225 diff: signature / same-ID / result-only | 53 / 12 / 3 | 73 / 17 / 2 |
| Same-ID semantic variants | 17 | 24 |
| Execution plans body / preflight / result (cap) | 2172 / 1193 / 1102 (2240 / 1230 / 1140) | 2732 / 1332 / 1284 (2800 / 1400 / 1320) |
| Typed codec wires (cap) | 1544 (1560) | 1614 (1650) |
| Scanner bodies (ceiling) | under 1500 | 1501 (1600) |
| Unprofiled wrapper invariants | 399 | 395 |
| `channels.joinChannel` wire IDs | 2 | 3 |

`channels.joinChannel` moved from result-only to a full signature change
because Layer 235 gave it a flags word. The four RPCs that stopped being
wire-invariant are `help.getConfig` (234, `config`),
`messages.reportReadMetrics` (235, `inputMessageReadMetric`),
`account.getAuthorizations` and `auth.acceptLoginToken` (237,
`authorization`).

## Code changes outside generation

- `telegram/message/sender.go`, `telegram/peers/channel.go`:
  `ChannelsJoinChannel` now takes `*tg.ChannelsJoinChannelRequest`.
- Tests that asserted "canonical is 233" now assert 232/233 are historical and
  bound their loops by the layer that introduced the feature
  (`tlprofile/layer232_test.go`, `tlprofile/layer233_test.go`).
- `tlprofile/wrapper_sparse_test.go` uses `help.getNearestDC` for the
  wire-invariant admission path.

## Tests

New `tlprofile/layer237_test.go`:

- canonical 237 with the new feed and joinChannel IDs;
- `updateSimBindState` rejected for 225–236 and `updateBotProfileWidgetQuery`
  for 225–234, bare and inside `Updates`, without touching the output buffer;
- `updateForYouSettings` (225–236) and `updateReadFeed` (225–234) dropped from
  `Updates`, kept in the canonical profile;
- historical 235/236 `feed.feedMessages` and `feed.feedMessagesNotModified`
  decode with empty settings, and canonical messages are written back
  byte-for-byte in the historical shape;
- historical `channels.joinChannel` decodes for 225–234;
- `authorization.sim_bind_primary` dropped for 225–236, kept in 237.

New `tlprofile/layer234_236_test.go`: retagged IDs per profile and new requests
unavailable before their layer (see the 234–236 reviews).
