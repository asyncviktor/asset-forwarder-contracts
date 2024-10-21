module external_bridge::external_bridge {
    use sui::coin::Coin;
    use sui::table::{Self, Table};
    use sui::balance;
    use std::string::{Self, String};
    use sui::event;
    use std::type_name;

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Errors
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    const ERR_PAUSED: u64 = 1;
    const ERR_NOT_PAUSED: u64 = 2;
    const ERR_UNKNOWN_ROLE: u64 = 3;
    const DST_NOT_EXIST: u64 = 4;
    const ERR_ZERO_AMOUNT:u64 = 5;

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Events
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public struct IUSDCDeposited has drop, copy {
        tx_type: u8,
        partner_id: u128,
        amount: u64, //NOTE: coin standard follows u64
        dest_chain_id_bytes: vector<u8>,
        usdc_nonce: u64,
        token: String,
        recipient: address, // 32 bytes vector
        depositor: address,
        data: vector<u8>,
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  AdminCap | ResourceSetterCap | PauseCap
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    public struct AdminCap has key, store {
        id: UID
    }

    public struct PauseCap has key, store {
        id: UID
    }

    public struct ResourceSetterCap has key, store {
        id: UID
    }


    public struct DestDetail has store, drop {
        domain_id: u32,
        base_fee: u64,
        ata_creation_fee: u64
    }

    public struct ExternalBridge has key {
        id: UID,
        initialized: bool,
        paused: bool,
        dst_details: Table<vector<u8>, DestDetail>, 
        balance: balance::Balance<sui::sui::SUI>
    }

    fun init(ctx: &mut TxContext) {
        let external_bridge = ExternalBridge {
            id: object::new(ctx),
            initialized: true,
            paused: false,
            dst_details: table::new(ctx),
            balance: balance::zero<sui::sui::SUI>(),
        };
        transfer::public_transfer(ResourceSetterCap {
            id: object::new(ctx)
        }, tx_context::sender(ctx));
        transfer::public_transfer(AdminCap {
            id: object::new(ctx)
        }, tx_context::sender(ctx));
        transfer::public_transfer(PauseCap {
            id: object::new(ctx)
        }, tx_context::sender(ctx));
        transfer::share_object(external_bridge)
    }

    public entry fun i_deposit_usdc<T: drop>(
        self: &mut ExternalBridge,
        fee_coins: &mut Coin<sui::sui::SUI>,
        usdc_coins: Coin<T>, 
        tx_type: u8,
        partner_id: u128,
        dest_chain_id_bytes: vector<u8>,
        mint_recipient: address, 
        data: vector<u8>,
        token_messenger_minter_state: &token_messenger_minter::state::State,
        message_transmitter_state: &mut message_transmitter::state::State,
        deny_list: &sui::deny_list::DenyList,
        treasury: &mut stablecoin::treasury::Treasury<T>,
        ctx: &mut TxContext
    ): (token_messenger_minter::burn_message::BurnMessage, message_transmitter::message::Message) {
        when_not_paused(self);
        assert!(self.dst_details.contains(dest_chain_id_bytes), DST_NOT_EXIST);
        let dst_detail = self.dst_details.borrow(dest_chain_id_bytes);
        // take fee
        let mut total_fee = dst_detail.base_fee;
        if (tx_type > 1) {
            total_fee = total_fee + dst_detail.ata_creation_fee;
        };
        if(total_fee != 0){
            let fee_balance = sui::coin::into_balance( sui::coin::split(fee_coins, total_fee, ctx));
            sui::balance::join(&mut self.balance, fee_balance);
        };

        let amount = sui::coin::value(&usdc_coins);
        let token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        let (burn_message, message)=  token_messenger_minter::deposit_for_burn::deposit_for_burn(
            usdc_coins, 
            dst_detail.domain_id, 
            mint_recipient, 
            token_messenger_minter_state, 
            message_transmitter_state, 
            deny_list, treasury, 
            ctx
        );
        event::emit(
            IUSDCDeposited {
                tx_type,
                partner_id,
                amount,
                dest_chain_id_bytes,
                usdc_nonce: message_transmitter::message::nonce(&message),
                token,
                recipient: mint_recipient,
                depositor: tx_context::sender(ctx),
                data,
            }      
        );
        (burn_message, message)
    }

    public entry fun rescue_fee(self: &mut ExternalBridge, _admin_cap: &mut AdminCap, amount: u64, recipient: address, ctx: &mut TxContext) {
        let mut value = amount;
        if(value == 0){
            value = sui::balance::value(&self.balance);
        };
        assert!(value > 0 , ERR_ZERO_AMOUNT);
        let balance = sui::balance::split(&mut self.balance, value);
        transfer::public_transfer(sui::coin::from_balance( balance, ctx), recipient) 
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Setters
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    public entry fun pause(self: &mut ExternalBridge, _pause_cap: &mut PauseCap, _ctx: &TxContext) {
        when_not_paused(self);
        self.paused = true;
    }

    public entry fun unpause(self: &mut ExternalBridge, _pause_cap: &mut PauseCap, __ctx: &TxContext) {
        when_paused(self);
        self.paused = false;
    }

    public entry fun grant_role(_admin_cap: &mut AdminCap, role_type: u8, grant_to: address, ctx: &mut TxContext) {
        if(role_type == 0){
            transfer::public_transfer(AdminCap{
                id: object::new(ctx)
            } ,grant_to)
        } else {
            if(role_type == 1) {
                transfer::public_transfer(ResourceSetterCap{
                    id: object::new(ctx)
                } ,grant_to)
            } else {
                if(role_type == 2) {
                    transfer::public_transfer(PauseCap{
                        id: object::new(ctx)
                    } ,grant_to)
                } else {
                    abort ERR_UNKNOWN_ROLE
                }
            }
        }
    }
    
    public entry fun revoke_pause_role(_admin_cap: &mut AdminCap, pause_cap: PauseCap, _ctx: &mut TxContext) {
        let PauseCap {
            id
        } = pause_cap;
        id.delete()
    }

    public entry fun revoke_resource_setter_role(_admin_cap: &mut AdminCap, resource_setter_cap: ResourceSetterCap, _ctx: &mut TxContext) {
        let ResourceSetterCap {
            id
        } = resource_setter_cap;
        id.delete()
    }

    public entry fun renounce_admin_cap(admin_cap : AdminCap, _ctx: &TxContext) {
        let AdminCap {
            id
        } = admin_cap;
        id.delete()
    }

    public entry fun renounce_pause_cap(pause_cap : PauseCap, _ctx: &TxContext) {
        let PauseCap {
            id
        } = pause_cap;
        id.delete()
    }

    public entry fun renounce_resource_setter_cap(resource_setter_cap : ResourceSetterCap, _ctx: &TxContext) {
        let ResourceSetterCap {
            id
        } = resource_setter_cap;
        id.delete()
    }

    public entry fun set_dest_details(
        self: &mut ExternalBridge,
        _resource_setter_cap: &mut ResourceSetterCap,
        dest_chain_id_bytes: vector<u8> ,
        domain_id: u32,
        base_fee: u64,
        ata_creation_fee: u64,
        _ctx: &TxContext
    )  {
        // if already exist override it
        if(self.dst_details.contains(dest_chain_id_bytes)){
            let dst_detail = self.dst_details.borrow_mut(dest_chain_id_bytes);
            dst_detail.domain_id = domain_id;
            dst_detail.base_fee = base_fee;
            dst_detail.ata_creation_fee = ata_creation_fee;
        }else {
            self.dst_details.add(dest_chain_id_bytes, DestDetail {
                domain_id,
                base_fee,
                ata_creation_fee
            });
        };
    }

    public entry fun unset_dest_details(
        self: &mut ExternalBridge,
        _resource_setter_cap: &mut ResourceSetterCap,
       dest_chain_id_bytes: vector<u8>,
        _ctx: &TxContext
    )  {
        assert!(self.dst_details.contains(dest_chain_id_bytes), DST_NOT_EXIST);
        self.dst_details.remove(dest_chain_id_bytes);
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Modifiers
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    fun when_not_paused(self: &ExternalBridge) {
        assert!(!self.paused, ERR_PAUSED);
    }

    fun when_paused(self: &ExternalBridge) {
        assert!(self.paused, ERR_NOT_PAUSED);
    }

}   