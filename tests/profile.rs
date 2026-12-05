use app::config::edge::Edge;
use laravel::testing::prelude::*;
use laravel::time::civil;

#[laravel::test]
async fn profile_page_is_cacheable_at_the_edge(app: Application) {
    let edge = app.config().section::<Edge>();
    let response = app.get("/").await;

    response
        .assert_ok()
        .assert_header_missing("set-cookie")
        .assert_header_contains("cache-control", "public")
        .assert_header_contains("cache-control", &format!("max-age={}", edge.max_age.as_secs()))
        .assert_header_contains("cache-control", &format!("s-maxage={}", edge.s_maxage.as_secs()))
        .assert_header_present("etag");

    let etag = response.header("etag").expect("ETag header should be present");

    app.get("/").header("if-none-match", etag).await.assert_status(304);
}

#[laravel::test]
async fn profile_page_displays_personal_information(app: Application) -> laravel::Result<()> {
    let fixed_date = civil::date(2026, 12, 5).at(12, 0, 0, 0).in_tz("UTC")?;
    app.travel_to(fixed_date);

    app.get("/")
        .await
        .assert_ok()
        .assert_view_is("profile")
        .assert_see("Jan Willem Kaper")
        .assert_see("Engineering Manager")
        .assert_see("Paragin Group")
        .assert_see("Amersfoort, The Netherlands")
        .assert_see("Work")
        .assert_see("Contact")
        .assert_see("Remindo")
        .assert_see("https://www.linkedin.com/in/jwkaper/")
        .assert_see("kapersoft@gmail.com")
        .assert_see_html("&copy; 2026 Kapersoft bv");

    Ok(())
}

#[laravel::test]
async fn profile_page_returns_not_found_for_unknown_routes(app: Application) {
    app.get("/unknown-page")
        .await
        .assert_not_found()
        .assert_header_missing("cache-control");
}

#[laravel::test]
async fn static_assets_are_served_from_public(app: Application) {
    app.get("/images/headshot.jpg")
        .await
        .assert_ok()
        .assert_header_missing("set-cookie");

    app.get("/robots.txt").await.assert_ok().assert_see("User-agent: *");
}

#[laravel::test]
async fn health_endpoint_responds_successfully_without_cookies(app: Application) {
    app.get("/up").await.assert_ok().assert_header_missing("set-cookie");
}
