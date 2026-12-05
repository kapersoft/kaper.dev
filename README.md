# [kaper.dev](https://kaper.dev)

Personal profile site for [Jan Willem Kaper](https://github.com/kapersoft), built with [Laravel for Go](https://laravel.com/go).

## Customization

Profile content, roles, and links live in `handlers/profile/data.go`.

Replace `public/images/headshot.jpg` with your own photo.

## Development

Requires Go 1.27 or later.

```bash
cp .env.example .env
go run .
```

The server listens on `http://127.0.0.1:8000` by default.

## Building for Production

```bash
go build -o app .
./app
```

## Testing

```bash
go test -race ./...
```

## Security

If you discover any security related issues, please email <kapersoft@gmail.com> instead of using the issue tracker.

## License

The MIT License (MIT). Please see [License File](LICENSE.txt) for more information.
