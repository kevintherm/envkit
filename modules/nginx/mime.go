package nginx

// The generated config cannot assume the selected nginx distribution ships
// a mime.types file at any particular path.
const mimeTypes = `    types {
        text/html                         html htm;
        text/css                          css;
        text/javascript                   js mjs;
        text/plain                        txt;
        application/json                  json map;
        application/manifest+json         webmanifest;
        application/xml                   xml;
        application/pdf                   pdf;
        application/wasm                  wasm;
        image/avif                        avif;
        image/gif                         gif;
        image/jpeg                        jpeg jpg;
        image/png                         png;
        image/svg+xml                     svg;
        image/vnd.microsoft.icon          ico;
        image/webp                        webp;
        font/otf                          otf;
        font/ttf                          ttf;
        font/woff                         woff;
        font/woff2                        woff2;
        audio/mpeg                        mp3;
        video/mp4                         mp4;
        video/webm                        webm;
    }
`
