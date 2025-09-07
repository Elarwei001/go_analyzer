#!/bin/bash
# Script to safely close only Go Analyzer WebUI testing tabs
# Preserves all other user Chrome tabs

echo "🎯 Closing Go Analyzer WebUI testing tabs only..."

osascript -e '
tell application "Google Chrome"
    set windowList to every window
    repeat with theWindow in windowList
        set tabList to every tab of theWindow
        repeat with theTab in tabList
            if title of theTab contains "Go-Analyzer-WebUI-Testing-Session" then
                close theTab
                log "Closed Go Analyzer tab: " & title of theTab
            end if
        end repeat
    end repeat
end tell
'

echo "✅ Go Analyzer tabs closed safely. Your other Chrome tabs are preserved!"