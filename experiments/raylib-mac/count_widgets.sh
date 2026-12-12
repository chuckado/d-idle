#!/bin/sh
# Lines per "// ---- widget:" / "// ---- views" / "// ---- run harness" section of main.c (non-blank, non-comment-only), for the code-size table.
cd "$(dirname "$0")"
awk '/^\/\/ ---- /{name=$0; sub(/^\/\/ ---- /,"",name); sub(/ \(.*/,"",name)} NF && $0 !~ /^[ \t]*\/\/ / {n[name]++} END{for(k in n) printf "%5d  %s\n", n[k], k}' main.c | sort -rn
printf "%5d  main.c total (non-blank, non-comment)\n" "$(awk 'NF && $0 !~ /^[ \t]*\/\/ /' main.c | wc -l)"
printf "%5d  panel.fs\n" "$(awk 'NF && $0 !~ /^[ \t]*\/\/ /' panel.fs | wc -l)"
