# Layer 234 schema review

Source: official Telegram Desktop `v7.4.7` (stable, `AppBetaVersion = false`;
`v7.4.6` is the same Layer), commit `85d5563847`. `manifest.json` locks the Git
blob `b9c404bb5d20379226a79b10d2c6900a2d074e9a` and normalized SHA-256
`4f9282f98a5c4044abcbec290143e62ba744a0dcb48b2f5d2f37f7af15b7d454`.
Imported with `cmd/layerimport`. No client
patch is part of the schema import.

Layers 234–237 were imported together; canonical is 237 and 234 is an exact
historical profile. The locked budgets for the whole window are in
[LAYER237_REVIEW.md](LAYER237_REVIEW.md).

Relative to Layer 233 the schema adds 29 definitions and changes 20.

## Changed definitions

Same ID, optional flags only:

| Definition | Added |
|---|---|
| `config#cc1a241e` | `fpnv_allowed:flags.17?true` |
| `payments.getResaleStarGifts#7a5fa236` | `ton_only:flags.6?true`, `fragment_only:flags.7?true` |
| `walletTransaction#952dc143` | `suspected_spam:flags.8?true` |

Retagged, optional fields added:

| Definition | Layer 233 | Layer 234 | Added |
|---|---|---|---|
| `communityFull` | `#cbb7a507` | `#706702fb` | `notify_settings` |
| `draftMessage` | `#60fe3294` | `#9cb1d4fa` | `ai_style` |
| `draftMessageEmpty` | `#1b0c841a` | `#22c44bc8` | `ai_style` |
| `messageActionGramTransfer` | `#9329ea33` | `#34f87469` | `onramp_provider_name` |
| `messages.dialogs` / `dialogsSlice` / `peerDialogs` | `#15ba6c40` / `#71e094f3` / `#3371c354` | `#2dfdd993` / `#d1747044` / `#a749f3e5` | `topics` |
| `updates.difference` / `differenceSlice` | `#f49ca0` / `#a8fb1981` | `#b78fca40` / `#7c52f53` | `topics` |
| `updates.channelDifference` / `channelDifferenceTooLong` | `#2064674e` / `#a4bcc6fe` | `#d29de13d` / `#15b37781` | `topics` |
| `messages.forumTopics` | `#367617d3` | `#a9ce6e95` | `top_icons` |
| `messages.getForumTopics` | `#3ba47bff` | `#c68c219a` | `icon_emoji_id`, `closed` |
| `pageBlockBlockquoteBlocks` | `#e6e47c4` | `#2613f896` | `collapsed` |
| `peerSettings` | `#f47741f7` | `#2441c84b` | `bot_inviter_id`, `bot_owner_id` |
| `starGiftUnique` | `#85f0a9cd` | `#87214192` | onchain/fixed sale fields, `offer_min_amount`, `fee_bps` |
| `updateChannelTooLong` | `#108d941f` | `#f4e4e5a` | `last_msg_id`, `last_msg_date` |

Nothing is removed or retyped.

New definitions: AI compose style (`aicompose.setChatStyle`,
`inputAiComposeStyle`), onchain star-gift sales and offers (`payments.*Onchain*`,
`payments.withdrawStarsRevenueToWallet`, the `walletOnchainGiftAction*`
constructors, `walletTransactionPeerOnchainGift`), transcription models
(`transcriptionModel`, `messages.getTranscriptionModels`),
`messages.inviteUsersToBot`, `messageActionBotInvite` and
`messageActionStarGiftOnchainOffer`.

No `Update` constructor is added and the MTProto service schema is unchanged.

## Compatibility decisions

Layer 234 creates no new policy obligation: no new update, no new required
field.

| Scenario | Decision |
|---|---|
| New optional fields encoded for 225–233 | Drop (generic optional-field default). Display, anti-spam, AI-compose and onchain-sale metadata; nothing about permissions, credentials or pts. |
| Retagged constructors | Historical IDs decode into the canonical Go type; the canonical encoder writes the profile's own ID. |
| New definitions in 225–233 | Unavailable (generic default). |
| `help.getConfig` | No longer wire-invariant (its `Config` result changed). Unprofiled admission now needs an exact profile; `tlprofile/wrapper_sparse_test.go` uses `help.getNearestDC` for the invariant path. |

## Tests

`tlprofile/layer234_236_test.go`: `peerSettings` is written as `#f47741f7`
for 233 and `#2441c84b` from 234, and `messages.getTranscriptionModels` is
unavailable to 233 but encodes for 234–237.
