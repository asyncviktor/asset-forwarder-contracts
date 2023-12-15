use super::*;
use schemars::JsonSchema;

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct InstantiateMsg {
    /// Role Name
    pub role: String,
    /// Contains the addresses of various members
    pub members: Vec<String>,
    /// The role of Admin
    pub admin_role: String,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub enum AccessControlExecuteMsg {
    GrantRole { role: String, addr: String },
    RevokeRole { role: String, addr: String },
    RenounceRole { role: String },
    SetUpRole { role: String, admin_role: String },
    UpdateRoleAdmin { role: String, admin_role: String },
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub enum AccessControlQueryMsg {
    HasRole { role: String, addr: String },
    RoleMemberCount { role: String },
    GetRoleAdmin { role: String },
}
