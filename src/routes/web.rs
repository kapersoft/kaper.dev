use laravel::prelude::*;

use crate::http::handlers::profile;

pub fn routes(route: &mut Router) {
    route.get("/", profile::show);
}
