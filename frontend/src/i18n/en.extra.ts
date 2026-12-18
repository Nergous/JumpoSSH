// Quick connect, recents, diagnostics, host key replacement, update guard. Mounted as `extra: enExtra`.
// vue-i18n: never write the characters { } @ | $ outside of {param} placeholders.
export const enExtra = {
  quick: {
    connectTo: 'Connect to {spec}',
    hint: 'Connects without saving the server',
    recent: 'Recent',
    recentLabel: 'Recent quick connections',
    clearRecent: 'Clear the recent list',
    listLabel: 'Quick connect',
  },
  failure: {
    label: 'Connection failed: what to do',
    reconnect: 'Reconnect',
    copyDiagnostics: 'Copy diagnostics',
    diagnosticsCopied: 'Diagnostics copied to the clipboard',
    copyFailed: 'Could not copy to the clipboard',
    diagnosticsFailed: 'Could not collect the diagnostics',
    replaceKey: 'Replace host key…',
    hop: 'Failed at {hop}',
    hint: {
      network: 'The server could not be reached. Check the network, the address and the port.',
      timeout: 'The server did not answer in time. Check the network and the firewall.',
      auth: 'The server did not accept the login. Check the user name, the password or the key in the server editor.',
      hostkey_changed: 'The key of the server differs from the one stored earlier.',
      hostkey_rejected: 'The server key was not trusted, so the connection was not made.',
      interactive: 'The server needs an answer (a password, a code or a key confirmation). Reconnect to be asked.',
      other: 'The connection could not be made.',
    },
  },
  hostKey: {
    title: 'Replace the host key?',
    warning: 'The key of this server has changed. That can happen after the server was reinstalled, but it can also mean that someone is intercepting the connection. Compare the new fingerprint with the one the server administrator gives you by another channel before you continue.',
    host: 'Host',
    oldKeys: 'Stored fingerprint',
    newKey: 'New fingerprint',
    unknown: 'unknown',
    file: 'Stored in {path}',
    confirm: 'Replace the key and reconnect',
    cancel: 'Cancel',
    failed: 'Could not replace the host key',
  },
  update: {
    openSessions: 'Open connections: {n}. The update restarts the program and closes them.',
    installAnyway: 'Install and restart anyway',
    cannotInstall: 'This installation cannot update itself. Update it with your package manager or download the new version from the project page.',
  },
}
