# pixelcast

Render images and animated GIFs directly in your terminal using ANSI truecolor
and Unicode half-blocks. Single static binary, no runtime dependencies.

```
pixelcast photo.jpg
pixelcast spinner.gif
```

## How it works

Each terminal cell encodes **two vertical pixels** with the `▀` (upper half block)
glyph: the glyph's foreground color is the top pixel, its background color is the
bottom pixel. This doubles vertical resolution and keeps pixels roughly square.

## Status

Work in progress. See [PROJECT_IDEAS.md](../PROJECT_IDEAS.md) for the broader context.

## License

MIT — see [LICENSE](LICENSE).
