// Demo bridge for the README screenshots. It replaces the desktop framework (the frontend's shell, see
// frontend/src/lib/shell.ts) in a plain browser, so the real frontend can be rendered with made-up data.
// Nothing here talks to a network, a real server or the user's configuration.
;(() => {
  const handlers = {}
  const emit = (name, payload) => (handlers[name] || []).slice().forEach((h) => h(payload))
  window.__emit = emit

  const utf8 = (s) => new TextEncoder().encode(s)
  const b64 = (bytes) => {
    let bin = ''
    bytes.forEach((b) => (bin += String.fromCharCode(b)))
    return btoa(bin)
  }
  const term = (id, text) => {
    const bytes = utf8(text)
    emit('term:data', { id, data: b64(bytes), size: bytes.length })
  }

  window.runtime = {
    EventsOn(name, cb) {
      ;(handlers[name] ||= []).push(cb)
      return () => (handlers[name] = handlers[name].filter((h) => h !== cb))
    },
    WindowMinimise() {},
    WindowToggleMaximise() {},
    WindowIsMaximised: async () => false,
    ClipboardGetText: async () => '',
    ClipboardSetText: async () => true,
    BrowserOpenURL() {},
  }

  // --- data ---------------------------------------------------------------------------------
  const settings = { defaultRoute: '', autoReconnect: true, updateUrl: '', defaultUpdateUrl: 'https://github.com/Nergous/JumpoSSH/releases/latest/download/latest.json', checkUpdates: true, editor: '' }
  const groups = [
    { id: 'g-prod', name: 'Production', route: 'r-bastion' },
    { id: 'g-stage', name: 'Staging', route: '' },
    { id: 'g-lab', name: 'Home lab', route: 'direct' },
  ]
  const routes = [
    { id: 'r-bastion', name: 'Office bastion', hops: [{ host: 'bastion.example.com', user: 'jump', port: 22 }] },
    {
      id: 'r-edge',
      name: 'Edge, two hops',
      hops: [
        { host: 'gw.example.com', user: 'jump', port: 22 },
        { host: '10.20.0.5', user: 'ops', port: 2222 },
      ],
    },
  ]
  const srv = (id, name, host, user, group, tags, favorite, routeName, hasPassword = false, port = 22) => ({
    id, name, host, user, port, hasPassword, group, tags, favorite, routeName,
  })
  const servers = [
    srv('web-01', 'web-01', '10.10.1.11', 'deploy', 'g-prod', ['web', 'nginx'], true, 'Office bastion'),
    srv('web-02', 'web-02', '10.10.1.12', 'deploy', 'g-prod', ['web', 'nginx'], false, 'Office bastion'),
    srv('db-01', 'db-01', '10.10.2.21', 'postgres', 'g-prod', ['database'], true, 'Office bastion'),
    srv('cache-01', 'cache-01', '10.10.2.31', 'redis', 'g-prod', ['cache'], false, 'Office bastion'),
    srv('stage-api', 'stage-api', '10.30.0.8', 'deploy', 'g-stage', ['api'], false, ''),
    srv('stage-web', 'stage-web', '10.30.0.9', 'deploy', 'g-stage', ['web'], false, ''),
    srv('nas', 'nas', '192.168.1.20', 'admin', 'g-lab', ['storage'], false, '', true),
    srv('pi-hole', 'pi-hole', '192.168.1.2', 'pi', 'g-lab', ['dns'], false, '', true),
    srv('edge-eu', 'edge-eu', '172.16.4.40', 'ops', '', ['edge'], false, 'Edge, two hops'),
  ]
  const overview = () => ({
    dir: 'C:\\Users\\demo\\AppData\\Roaming\\jumpossh',
    error: '',
    version: '1.0.0',
    storage: 'system',
    storageReason: '',
    storageError: '',
    servers,
    groups,
    routes,
    settings,
  })
  const endpoint = (e) => ({
    id: e.id || '', host: e.host, user: e.user, port: e.port, auth: e.hasPassword ? 'password' : 'key',
    keyPath: e.hasPassword ? '' : '~/.ssh/id_ed25519', hasPassword: !!e.hasPassword, password: '', passwordAction: 'keep',
  })
  const editable = () => ({
    servers: servers.map((s) => ({ ...endpoint(s), name: s.name, group: s.group, tags: s.tags, favorite: s.favorite, route: '' })),
    groups,
    routes: routes.map((r) => ({ id: r.id, name: r.name, hops: r.hops.map((h) => endpoint({ ...h, id: '' })) })),
    defaultRoute: '',
    revision: 'demo',
  })

  // --- scripted terminal sessions -------------------------------------------------------------
  const E = '\x1b['
  const c = (n, s) => `${E}${n}m${s}${E}0m`
  const prompt = (host, user = 'deploy') => `${c('1;32', `${user}@${host}`)}:${c('1;34', '~')}$ `
  const sessions = {
    default: (s) =>
      `${c('90', `Welcome to Ubuntu 24.04.1 LTS (GNU/Linux 6.8.0-45-generic x86_64)`)}\r\n\r\n` +
      `${c('90', '  System load: 0.12    Processes: 143    Memory usage: 38%')}\r\n\r\n` +
      `${prompt(s.name, s.user)}uptime\r\n 09:14:07 up 41 days,  3:22,  2 users,  load average: 0.12, 0.09, 0.08\r\n` +
      `${prompt(s.name, s.user)}docker ps --format 'table {{.Names}}\\t{{.Status}}\\t{{.Ports}}'\r\n` +
      `${c('1', 'NAMES          STATUS         PORTS')}\r\n` +
      `api            Up 6 days      0.0.0.0:8080->8080/tcp\r\n` +
      `worker         Up 6 days\r\n` +
      `redis          Up 41 days     127.0.0.1:6379->6379/tcp\r\n` +
      `${prompt(s.name, s.user)}tail -n 4 /var/log/nginx/access.log\r\n` +
      `203.0.113.7 - - [18/Dec/2026:09:13:52 +0300] "GET /health HTTP/1.1" ${c('32', '200')} 2 "-" "kube-probe/1.30"\r\n` +
      `203.0.113.9 - - [18/Dec/2026:09:13:58 +0300] "GET /api/v1/orders HTTP/1.1" ${c('32', '200')} 1842 "-" "Mozilla/5.0"\r\n` +
      `203.0.113.9 - - [18/Dec/2026:09:14:01 +0300] "POST /api/v1/orders HTTP/1.1" ${c('32', '201')} 311 "-" "Mozilla/5.0"\r\n` +
      `198.51.100.4 - - [18/Dec/2026:09:14:05 +0300] "GET /robots.txt HTTP/1.1" ${c('33', '404')} 146 "-" "curl/8.5.0"\r\n` +
      `${prompt(s.name, s.user)}`,
    'db-01': (s) =>
      `${prompt(s.name, s.user)}psql -c 'select now(), version();' app\r\n` +
      `              now              |                     version\r\n` +
      `-------------------------------+--------------------------------------------------\r\n` +
      ` 2026-12-18 09:14:11.402+03    | PostgreSQL 16.4 (Ubuntu 16.4-1) on x86_64-linux-gnu\r\n(1 row)\r\n\r\n` +
      `${prompt(s.name, s.user)}systemctl status postgresql --no-pager | head -n 4\r\n` +
      `${c('1;32', '●')} postgresql.service - PostgreSQL RDBMS\r\n` +
      `     Loaded: loaded (/usr/lib/systemd/system/postgresql.service; enabled)\r\n` +
      `     Active: ${c('1;32', 'active (exited)')} since Mon 2026-11-07 05:52:10 MSK; 41 days ago\r\n` +
      `${prompt(s.name, s.user)}`,
  }

  // --- remote file system for the file manager ---------------------------------------------
  const day = 86400000
  const now = Date.now()
  const f = (dir, name, size, ago, mode = '-rw-r--r--') => ({ name, path: `${dir}/${name}`, size, mode, isDir: false, isLink: false, modTime: now - ago * day })
  const d = (dir, name, ago) => ({ name, path: `${dir}/${name}`, size: 4096, mode: 'drwxr-xr-x', isDir: true, isLink: false, modTime: now - ago * day })
  const tree = {
    '/home/deploy': [
      d('/home/deploy', 'app', 1), d('/home/deploy', 'backups', 3), d('/home/deploy', 'logs', 0), d('/home/deploy', 'releases', 6),
      f('/home/deploy', '.bashrc', 3771, 120), f('/home/deploy', 'deploy.sh', 2418, 9, '-rwxr-xr-x'),
      f('/home/deploy', 'docker-compose.yml', 1693, 2), f('/home/deploy', 'nginx.conf', 5120, 14), f('/home/deploy', 'notes.txt', 612, 30),
    ],
    '/home/deploy/logs': [
      f('/home/deploy/logs', 'access.log', 48230112, 0), f('/home/deploy/logs', 'error.log', 91320, 0), f('/home/deploy/logs', 'worker.log', 2210344, 1),
    ],
  }

  // --- Go methods -----------------------------------------------------------------------------
  const App = {
    // A copy, like the real bridge (Wails serialises the answer): the page must not share objects with this demo.
    Servers: async () => JSON.parse(JSON.stringify(overview())),
    SetFavorite: async (id, favorite) => { const s = servers.find((x) => x.id === id); if (s) s.favorite = favorite },
    SetServerGroup: async (id, group) => { const s = servers.find((x) => x.id === id); if (s) s.group = group },
    SetServerTags: async (id, tags) => { const s = servers.find((x) => x.id === id); if (s) s.tags = tags },
    DeleteServer: async (id) => { const i = servers.findIndex((x) => x.id === id); if (i >= 0) servers.splice(i, 1) },
    EditableConfig: async () => editable(),
    Connect: async (sid, serverId) => {
      const s = servers.find((x) => x.id === serverId) || servers[0]
      ;(window.__sids ||= []).push(sid)
      if (s.id === 'edge-eu') {
        // A changed host key: shows the failure strip with its actions.
        setTimeout(() => {
          emit('term:state', {
            id: sid, state: 'failed', kind: 'hostkey_changed', hop: 'ops@172.16.4.40:22',
            message: 'ssh: handshake failed: knownhosts: key mismatch',
            hostname: '172.16.4.40', fingerprint: 'SHA256:q0Zl8m2Jt6y1b0kC3vXr9D4aWnPfH7eUoYhT5sGdL2E',
            oldFingerprints: 'SHA256:V3xTnA9kP1mHcQ0rLw8yBfZs4DjUe6oGiN2tRaKq7Xc', knownHosts: 'C:\\Users\\demo\\.ssh\\known_hosts',
          })
        }, 150)
        return
      }
      setTimeout(() => {
        emit('term:state', { id: sid, state: 'connected', message: '' })
        setTimeout(() => term(sid, (sessions[s.id] || sessions.default)(s)), 60)
      }, 150)
    },
    Export: async () => 'C:\\\\Users\\\\demo\\\\Documents\\\\jumpossh-export.json',
    SftpOpen: async () => ({ home: '/home/deploy' }),
    SftpList: async (_sid, dir) => tree[dir] || [],
    SftpExists: async () => [],
    CheckUpdate: async () => ({ available: false, current: '1.0.0', version: '', notes: '', configured: false, canInstall: true, sessions: 0 }),
    SftpDownload: async () => 't-demo',
  }
  window.__jumpoShell = {
    call: async (method, args) => (typeof App[method] === 'function' ? App[method](...args) : undefined),
    on: (name, cb) => window.runtime.EventsOn(name, cb),
    minimise() {},
    toggleMaximise() {},
    isMaximised: async () => false,
    readClipboard: async () => '',
    writeClipboard: async () => {},
    openURL() {},
  }
})()
