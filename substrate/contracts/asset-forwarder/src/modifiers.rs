mod modifers {
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Modifiers
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    use crate::{
        asset_forwarder::AssetForwarder,
        constants::{ADMIN_ROLE, MAX_TRANSFER_SIZE, PAUSER_ROLE, RESOURCE_SETTER},
        types::{Bytes, Bytes32, Error, Result},
        utils::{_get_utf8_bytes_to_string, keccak256},
    };
    use ink::codegen::Env;

    pub(crate) fn _only_gateway(instance: &AssetForwarder) -> Result<()> {
        if instance.gateway != instance.env().caller() {
            return Err(Error::OnlyGateway());
        }
        Ok(())
    }

    pub(crate) fn _only_from_router_chain(
        instance: &AssetForwarder,
        src_chain_id: Bytes,
    ) -> Result<()> {
        if instance.router_chain_id != src_chain_id {
            return Err(Error::OnlyRouterChain());
        }
        Ok(())
    }

    /// Modifier to make a function callable only when the contract is not paused.
    pub(crate) fn _when_not_paused(instance: &AssetForwarder) -> Result<()> {
        if instance.get_pause_value() {
            return Err(Error::IsPaused());
        }
        Ok(())
    }

    /// Modifier to make a function callable only when the contract is not paused.
    pub(crate) fn _when_paused(instance: &AssetForwarder) -> Result<()> {
        if !instance.get_pause_value() {
            return Err(Error::IsUnpaused());
        }
        Ok(())
    }

    pub(crate) fn _is_expected_sender(
        instance: &AssetForwarder,
        request_sender: &Bytes,
    ) -> Result<()> {
        let request_sender_str = _get_utf8_bytes_to_string(request_sender);
        let expected_request_sender: Bytes32 = keccak256(&request_sender_str.as_bytes().to_vec());
        if expected_request_sender != instance.get_router_middleware_base() {
            return Err(Error::InvalidSenderOrSrcChainId());
        }
        Ok(())
    }

    pub(crate) fn _is_in_limit(amount: u128) -> Result<()> {
        if amount > MAX_TRANSFER_SIZE {
            return Err(Error::AmountToLarge());
        }
        Ok(())
    }

    pub(crate) fn _is_not_executed(instance: &AssetForwarder, message_hash: Bytes32) -> Result<()> {
        let exec_record: bool = instance.get_execute_record(message_hash);
        if exec_record {
            return Err(Error::AlreadyExecuted());
        }
        Ok(())
    }

    pub(crate) fn _only_admin(instance: &AssetForwarder) -> Result<()> {
        if !instance.has_role(ADMIN_ROLE.to_vec(), instance.env().caller()) {
            return Err(Error::OnlyAdmin());
        }
        Ok(())
    }

    pub(crate) fn _only_resource_setter(instance: &AssetForwarder) -> Result<()> {
        if !instance.has_role(RESOURCE_SETTER.to_vec(), instance.env().caller()) {
            return Err(Error::OnlyResourceSetter());
        }
        Ok(())
    }

    pub(crate) fn _only_pauser(instance: &AssetForwarder) -> Result<()> {
        if !instance.has_role(PAUSER_ROLE.to_vec(), instance.env().caller()) {
            return Err(Error::OnlyPauser());
        }
        Ok(())
    }
}

pub(crate) use modifers::*;
