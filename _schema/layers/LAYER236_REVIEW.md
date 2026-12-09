# Layer 236 schema review

Source: official Telegram Desktop `v7.5.1` (stable, `AppBetaVersion = false`;
`v7.5.0` is the same Layer), commit `ba156448df`. `manifest.json` locks the Git
blob `225fb5a7082b687ab4654c2b2b6d6b2947d9fd42` and normalized SHA-256
`8a1c4c46f42ec4dc4ce837284494a98b019ae6e8cbcfcf710a39fccdb21dcf41`.
Imported with `cmd/layerimport`. No client
patch is part of the schema import.

Layers 234–237 were imported together; canonical is 237 and 236 is an exact
historical profile. Budgets are in [LAYER237_REVIEW.md](LAYER237_REVIEW.md).

## Changed definitions

| Definition | Layer 235 | Layer 236 |
|---|---|---|
| `messages.sponsoredMessages` | `#ffda656d` | `#9aa4ce9f`, adds `first_after_posts:flags.3?int` |

New definitions: wallet staking (`walletStakingInfo`, `walletStakingPrepared`,
`walletStakingActionDeposit`, `walletStakingActionWithdraw`,
`walletStakingActionWithdrawPending`, `walletTransactionPeerStaking`,
`wallet.getStakingInfo`, `wallet.stake`, `wallet.unstake`) and
`feed.getSponsoredMessages`.

No `Update` constructor and no required field is added.

## Compatibility decisions

No new policy entry.

| Scenario | Decision |
|---|---|
| `messages.sponsoredMessages.first_after_posts` for 225–235 | Drop (generic optional-field default); historical profiles keep `#ffda656d`. Ad placement only. |
| Wallet staking and `feed.getSponsoredMessages` in 225–235 | Unavailable (generic default). Staking is reached only through its own new methods, so a historical client can neither start nor observe it. |

## Tests

`tlprofile/layer234_236_test.go`: `messages.sponsoredMessages` is written as
`#ffda656d` for 235 and `#9aa4ce9f` from 236; `feed.getSponsoredMessages` and
`wallet.getStakingInfo` are unavailable to 235 but encode for 236–237.
