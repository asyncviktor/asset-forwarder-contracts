// Copyright (c) Mysten Labs, Inc.
// SPDX-License-Identifier: Apache-2.0

module lp_token::usdc {
    use std::option;
    use sui::tx_context::{Self, TxContext};
    use sui::transfer;
    use sui::coin::{Self,TreasuryCap};

    /// Name of the coin
    public struct USDC has drop {}

    fun init(_witness: USDC, ctx: &mut TxContext) {
        let (treasury_cap, metadata) = coin::create_currency(
            _witness,
            6,
            b"USDC",
            b"USDC",
            // TODO: add appropriate description and logo url
            b"Testing USDC",
            option::none(),
            ctx
        );
        transfer::public_freeze_object(metadata);
        transfer::public_transfer(treasury_cap, tx_context::sender(ctx))
    }

    // only address own TokenMinter can call this 
    public fun mint(treasury_cap: &mut TreasuryCap<USDC>, recipient: address, amount: u64, ctx: &mut TxContext) {
        let coins_minted: coin::Coin<USDC> = coin::mint<USDC>(treasury_cap, amount, ctx);
        transfer::public_transfer(coins_minted, recipient)
    }

    public entry fun burn(treasury_cap: &mut TreasuryCap<USDC>, coin: &mut coin::Coin<USDC>, amount: u64, ctx: &mut TxContext): u64 {
        coin::burn<USDC>(treasury_cap, coin::split(coin, amount, ctx))
    }
}
