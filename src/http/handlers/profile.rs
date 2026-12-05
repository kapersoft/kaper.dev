use laravel::prelude::*;
use laravel::view::View;

use crate::config::profile::PROFILE;

pub async fn show() -> View {
    let year = laravel::now().year();

    view("profile", data! { profile => &PROFILE, year })
}
