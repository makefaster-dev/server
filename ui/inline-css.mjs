// Inlines the shared render-blocking stylesheet into the document so first
// paint does not wait on a CSS round trip. Runs as part of `yarn build`.
import {readFileSync, writeFileSync} from 'node:fs';

const htmlPath = new URL('./build/index.html', import.meta.url).pathname;
let html = readFileSync(htmlPath, 'utf8');

html = html.replace(
    /<link rel="stylesheet"[^>]*href="\.\/(static\/[^"]+\.css)"[^>]*>/g,
    (tag, cssPath) => {
        const css = readFileSync(new URL(`./build/${cssPath}`, import.meta.url).pathname, 'utf8')
            // Asset URLs are relative to the stylesheet's directory; the
            // document lives one level up.
            .replace(/url\(\.\//g, 'url(./static/');
        return `<style>${css}</style>`;
    }
);

writeFileSync(htmlPath, html);
console.log('inlined shared stylesheets into the document');
