use laravel::Application;
use laravel::cookie::EncryptCookies;
use laravel::foundation::ApplicationBuilder;
use laravel::http::middleware::{CacheHeaders, PreventRequestForgery};
use laravel::session::StartSession;

use crate::config::edge::Edge;
use crate::routes;

pub fn configure() -> ApplicationBuilder {
    Application::configure()
        .with_routing(|routing, _| {
            routing.web(routes::web::routes).health("/up");
        })
        .with_middleware(|middleware, config| {
            let edge = config.section::<Edge>();
            let mut cache_headers = CacheHeaders::new()
                .public()
                .max_age(edge.max_age)
                .s_maxage(edge.s_maxage);

            if edge.etag {
                cache_headers = cache_headers.etag();
            }

            middleware.web(|web| {
                web.remove::<EncryptCookies>()
                    .remove::<StartSession>()
                    .remove::<PreventRequestForgery>()
                    .append(cache_headers);
            });
        })
}

pub fn create() -> Application {
    configure().create()
}
