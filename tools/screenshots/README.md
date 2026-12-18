# README screenshots

`shoot.mjs` renders the screenshots in `docs/screenshots`. It serves the built frontend (`frontend/dist`), injects
`bridge.js` (a stand-in for the Wails bridge with invented servers, files and terminal output) and drives the real
interface in a headless Chrome or Edge. Nothing talks to a network, a real server or your configuration.

```
cd frontend && npm ci && npm run build && cd ..
cd tools/screenshots
npm install
node shoot.mjs
```

Set `BROWSER_PATH` to a Chrome/Edge executable if none is found automatically. Edit the scenes at the end of
`shoot.mjs`, the demo data at the top of `bridge.js`.
