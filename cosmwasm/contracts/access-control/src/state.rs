use cw_storage_plus::Map;

pub const ROLE_MEMBERS: Map<(&str, &str), bool> = Map::new("role_members");
pub const ROLE_ADMIN: Map<&str, String> = Map::new("role_admin");
