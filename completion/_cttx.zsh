#compdef cttx

_cttx() {
    local -a contexts
    contexts=(${(f)"$(CTTX_COMPLETION_MODE=true command cttx 2>/dev/null)"})

    _arguments \
        '--connect[Context name]:context:compadd -a contexts' \
        '--config[Kubeconfig path]:file:_files' \
        '--list[List all contexts]' \
        '--init[Print shell function]' \
        '--help[Show help]' \
        '--version[Show version]'
}

_cttx "$@"
