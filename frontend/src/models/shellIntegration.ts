// What to add to the start file of a shell so that it reports its working directory (OSC 7, see
// terminalDir.ts). The user copies it; the program never writes to files on the server.
//
// Only "%" has to be escaped. A folder with control characters in its name is not reported: printed as it
// is, the name could carry escape sequences of its own. Inside tmux the report is wrapped so that tmux
// passes it on, which needs `set -g allow-passthrough on` there.

export type ShellName = 'bash' | 'zsh'

const report = (host: string) => `__jumpossh_cwd() {
  case $PWD in *[[:cntrl:]]*) return ;; esac
  local dir=\${PWD//\\%/%25}
  if [ -n "$TMUX" ]; then
    printf '\\033Ptmux;\\033\\033]7;file://%s%s\\033\\033\\\\\\033\\\\' "${host}" "$dir"
  else
    printf '\\033]7;file://%s%s\\033\\\\' "${host}" "$dir"
  fi
}`

export const SHELL_SNIPPETS: Record<ShellName, string> = {
  // Last in PROMPT_COMMAND, on a line of its own: what was there before still sees the exit status first,
  // and a trailing ";" in it does no harm.
  bash: `# JumpoSSH: report the current directory (~/.bashrc)
${report('$HOSTNAME')}
case $PROMPT_COMMAND in
  *__jumpossh_cwd*) ;;
  *) PROMPT_COMMAND=\${PROMPT_COMMAND:+$PROMPT_COMMAND$'\\n'}__jumpossh_cwd ;;
esac
`,
  zsh: `# JumpoSSH: report the current directory (~/.zshrc)
${report('$HOST')}
autoload -Uz add-zsh-hook
add-zsh-hook precmd __jumpossh_cwd
`,
}