import { describe, expect, it } from 'vitest'
import type { Snippet } from '../types'
import { badValue, builtinValues, encode, expand, findSnippets, isSecretName, looksDestructive, looksLikeSecret, offeredFor, runsAnyway, variablesOf } from './snippetModel'

const snippet = (extra: Partial<Snippet> = {}): Snippet => ({ id: 'n', name: 'n', text: 'ls', tags: [], run: true, confirm: false, servers: [], groups: [], steps: [], ...extra })

describe('variables', () => {
  it('asks for each one once, in order, and not for the built-in ones', () => {
    expect(variablesOf('ssh {{user}}@{{host}} {{service}} {{date}} {{file-name}} {{service}} {{файл}}')).toEqual(['service', 'file-name', 'файл'])
  })

  it('leaves templates of other programs alone', () => {
    const text = "docker ps --format '{{.Names}} {{json .}}' && echo \\{{end}} ${{x}"
    expect(variablesOf(text)).toEqual([])
    expect(expand(text, { end: 'NO' })).toBe("docker ps --format '{{.Names}} {{json .}}' && echo {{end}} ${{x}")
  })

  it('puts the values in once: a value is never expanded or read as a pattern', () => {
    expect(expand('{{a}} {{b}}', { a: '{{b}} $& $1', b: 'B' })).toBe('{{b}} $& $1 B')
    expect(expand('{{missing}} {{constructor}}', {})).toBe('{{missing}} {{constructor}}')
  })

  it('knows the login and the local date', () => {
    expect(builtinValues({ host: 'h', user: 'u' }, new Date(2026, 0, 5, 0, 1))).toEqual({ host: 'h', user: 'u', date: '2026-01-05' })
  })

  it('refuses an empty value and one with keys in it', () => {
    for (const v of ['', 'a\nb', 'a\r', '\x03', '\x1b[A', 'a\tb']) expect(badValue(v), JSON.stringify(v)).toBe(true)
    for (const v of [' ', 'nginx', 'ж b']) expect(badValue(v)).toBe(false)
  })

  it('knows a secret by its name', () => {
    for (const n of ['password', 'DB_PASS', 'apiKey', 'api-key', 'token', 'пароль']) expect(isSecretName(n), n).toBe(true)
    for (const n of ['service', 'file', 'path', 'key']) expect(isSecretName(n), n).toBe(false)
  })
})

describe('looksDestructive', () => {
  it.each([
    'rm -rf /tmp/x', 'sudo rm -v -r x', 'rm --recursive x', 'mkfs.ext4 /dev/sdb1', 'dd if=/dev/zero of=/dev/sda', 'cat x > /dev/sda', 'sudo reboot',
    'shutdown -h now', 'init 0', 'systemctl --now disable nginx', 'sudo systemctl stop nginx', 'kill -9 1', 'psql -c "DROP TABLE users"', 'delete from t',
    'find . -name x -delete', 'docker system prune -af', 'docker rm x', 'kubectl -n prod delete pod x', 'terraform destroy', 'git reset --hard',
    'git push origin main --force', 'iptables -F', 'chmod -R 777 /', ':(){ :|:& };:', 'ls\nrm -f x',
  ])('%s', (text) => {
    expect(looksDestructive(text)).toBe(true)
  })

  it.each(['ls -rf', 'systemctl status nginx', 'systemctl restart nginx', 'df -h', 'tail -f /var/log/x', 'kubectl get pods', 'docker ps', 'git status', 'chmod 644 x', 'echo confirm -r', 'dd if=/dev/sda bs=1M | wc'])(
    'not %s',
    (text) => {
      expect(looksDestructive(text)).toBe(false)
    },
  )
})

describe('looksLikeSecret', () => {
  it.each([
    'export PASSWORD=hunter22', 'DB_PASSWORD="hunter22"', 'curl -H "Authorization: Bearer abcdefghijklmnop"', 'mysql -u root -phunter2', 'tool --password hunter22',
    'git clone https://me:hunter2@host/x', 'sshpass -p hunter2 ssh x', '-----BEGIN OPENSSH PRIVATE KEY-----', 'api_key: abcdef',
  ])('%s', (text) => {
    expect(looksLikeSecret(text)).toBe(true)
  })

  it.each([
    'export PASSWORD={{password}}', 'PASSWORD="{{password}}" x', 'PASSWORD=$PASS', 'PASSWORD="$PASS"', 'mysql -u root -p', 'mysql -p{{password}}', 'tool --password {{password}}',
    'tool --password --force', 'sudo passwd root', 'cat token.txt', 'curl https://host:8080/x', 'ls -la',
  ])('not %s', (text) => {
    expect(looksLikeSecret(text)).toBe(false)
  })
})

describe('the list', () => {
  it('offers a bound snippet only where it belongs', () => {
    const web = { id: 's1', group: 'g1' }
    expect(offeredFor(snippet(), web)).toBe(true)
    expect(offeredFor(snippet(), null)).toBe(true)
    expect(offeredFor(snippet({ servers: ['s1'] }), web)).toBe(true)
    expect(offeredFor(snippet({ groups: ['g1'] }), web)).toBe(true)
    expect(offeredFor(snippet({ servers: ['s2'], groups: ['g2'] }), web)).toBe(false)
    expect(offeredFor(snippet({ servers: ['s1'] }), null)).toBe(false)
    expect(offeredFor(snippet({ groups: ['g1'] }), { id: 'x', group: '' })).toBe(false)
  })

  it('finds by name, tag and text; names first', () => {
    const list = [snippet({ name: 'Zed', text: 'journalctl -u nginx' }), snippet({ name: 'nginx reload' }), snippet({ name: 'Alpha', tags: ['nginx'] }), snippet({ name: 'Other' })]
    expect(findSnippets(list, 'NGINX').map((s) => s.name)).toEqual(['nginx reload', 'Alpha', 'Zed'])
    expect(findSnippets(list, 'nginx rel').map((s) => s.name)).toEqual(['nginx reload'])
    expect(findSnippets(list, ' ').map((s) => s.name)).toEqual(['Alpha', 'nginx reload', 'Other', 'Zed'])
  })
})

describe('encode', () => {
  it('types one line, with or without Enter', () => {
    expect(encode('ls', true, true)).toBe('ls\r')
    expect(encode('ls', false, false)).toBe('ls')
  })

  it('marks several lines as a paste only where that is understood', () => {
    expect(encode('a\nb', true, true)).toBe('\x1b[200~a\rb\x1b[201~\r')
    expect(encode('a\nb', false, true)).toBe('\x1b[200~a\rb\x1b[201~')
    expect(encode('a\nb', true, false)).toBe('a\rb\r')
    expect(encode('a\tb', false, true)).toBe('\x1b[200~a\tb\x1b[201~')
  })

  it('knows when "only paste" cannot be kept', () => {
    expect(runsAnyway('a\nb', false, false)).toBe(true)
    expect(runsAnyway('a\nb', false, true)).toBe(false)
    expect(runsAnyway('a', false, false)).toBe(false)
    expect(runsAnyway('a\nb', true, false)).toBe(false)
  })
})
