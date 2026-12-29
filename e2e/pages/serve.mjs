// Gives a folder the way GitHub Pages does: under /name/, and 404.html for any
// address that is not a file. node serve.mjs folder name port
import { createReadStream, statSync } from 'node:fs'
import { createServer } from 'node:http'
import { extname, join, normalize, resolve } from 'node:path'

const [folder, name, port] = [resolve(process.argv[2]), process.argv[3], Number(process.argv[4])]
const types = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.gz': 'application/gzip', '.wasm': 'application/wasm', '.json': 'application/json', '.woff2': 'font/woff2' }
const size = (file) => {
  const s = statSync(file, { throwIfNoEntry: false })
  return s?.isFile() ? s.size : -1
}
createServer((request, response) => {
  const path = normalize(decodeURIComponent(new URL(request.url, 'http://localhost').pathname))
  let file = path.startsWith(`/${name}/`) ? join(folder, path.slice(name.length + 1)) : ''
  if (file.endsWith('/')) file += 'index.html'
  const found = file && size(file) >= 0
  if (!found) file = join(folder, '404.html')
  response.writeHead(found ? 200 : 404, { 'Content-Type': types[extname(file)] ?? 'application/octet-stream', 'Content-Length': size(file) })
  createReadStream(file).pipe(response)
}).listen(port, '127.0.0.1')
