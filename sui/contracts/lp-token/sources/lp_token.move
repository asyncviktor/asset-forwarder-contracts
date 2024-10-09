// Copyright (c) Mysten Labs, Inc.
// SPDX-License-Identifier: Apache-2.0

module lp_token::usdc {
    use sui::coin::{Self, TreasuryCap};
    use sui::event;

    public struct Mint has drop, copy {
        amount: u64,
        recipient: address
    }

    public struct Burn has drop, copy {
        amount: u64,
        from: address
    }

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
        transfer::public_transfer(coins_minted, recipient);
        event::emit(Mint { amount, recipient })
    }

    public entry fun burn(treasury_cap: &mut TreasuryCap<USDC>, coin: &mut coin::Coin<USDC>, amount: u64, ctx: &mut TxContext) {
        coin::burn<USDC>(treasury_cap, coin::split(coin, amount, ctx));
        event::emit(Burn { amount, from: object::id_address(coin) })
    }
}
