# [kaper.dev](https://kaper.dev)

Personal profile site for [Jan Willem Kaper](https://github.com/kapersoft), built with [Laravel for Rust](https://github.com/laravel/rust).

## Customization

Profile content and links live in `src/config/profile.rs`.

Replace `public/images/headshot.jpg` with your own photo.

## Development

Requires Rust 1.99+ (Edition 2024).

```bash
cp .env.example .env
cargo run
```

The server listens on `http://127.0.0.1:8000` by default (configurable via `SERVER_HOST` and `SERVER_PORT`).

## Testing & Quality

```bash
cargo fmt --check
cargo clippy --all-targets -- -D warnings
cargo test
```

## Security

If you discover any security related issues, please email <kapersoft@gmail.com> instead of using the issue tracker.

## License

The MIT License (MIT). Please see [License File](LICENSE.txt) for more information.
