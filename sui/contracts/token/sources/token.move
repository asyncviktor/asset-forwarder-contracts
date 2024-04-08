// Copyright (c) Mysten Labs, Inc.
// SPDX-License-Identifier: Apache-2.0

module token::usdt {
    use std::option;
    use sui::tx_context::{Self, TxContext};
    use sui::transfer;
    use sui::coin;

    public struct USDT has drop {}

    fun init(_witness: USDT, ctx: &mut TxContext) {
        let (mut treasury_cap, metadata) = coin::create_currency(
            _witness,
            6,
            b"USDT",
            b"USDT",
            // TODO: add appropriate description and logo url
            b"Test USDT Token",
            option::none(),
            ctx
        );
        transfer::public_freeze_object(metadata);
        // 10^6 x 10^9
        coin::mint_and_transfer(&mut treasury_cap, 1000000000000000, tx_context::sender(ctx), ctx);
        transfer::public_transfer(treasury_cap, tx_context::sender(ctx))
    }
}
