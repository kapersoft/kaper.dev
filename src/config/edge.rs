use laravel::config::Section;
use laravel::time::ExactDuration;

/// Cache-Control directives for Laravel Cloud's edge network.
///
/// The edge cache is purged automatically on every deployment.
///
/// See <https://cloud.laravel.com/docs/network#cache-control>.
#[derive(Debug, Clone, Section)]
pub struct Edge {
    #[env("EDGE_CACHE_MAX_AGE", seconds, default = 3600)]
    pub max_age: ExactDuration,

    // Maximum s-maxage Cloudflare honors; edge cache is purged on every deploy...
    #[env("EDGE_CACHE_S_MAXAGE", seconds, default = 31_536_000)]
    pub s_maxage: ExactDuration,

    #[env("EDGE_CACHE_ETAG", default = true)]
    pub etag: bool,
}
