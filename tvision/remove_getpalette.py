#!/usr/bin/env python3
import re
import sys

def remove_getpalette(filename):
    with open(filename, 'r') as f:
        content = f.read()
    
    # Pattern to match GetPalette methods (handles multi-line)
    pattern = r'// GetPalette.*?\n(?:func.*?GetPalette.*?\{(?:[^}]|\n)*?\}\n)'
    
    # Remove all GetPalette methods
    new_content = re.sub(pattern, '', content, flags=re.MULTILINE | re.DOTALL)
    
    # Also handle cases where comment and function are on same line or different patterns
    pattern2 = r'func \([^)]+\) GetPalette\(\) \*TPalette \{[^}]*\}\n'
    new_content = re.sub(pattern2, '', new_content, flags=re.MULTILINE | re.DOTALL)
    
    # Clean up any orphaned GetPalette comments
    pattern3 = r'// GetPalette.*?\n'
    new_content = re.sub(pattern3, '', new_content)
    
    if new_content != content:
        with open(filename, 'w') as f:
            f.write(new_content)
        print(f"Updated {filename}")
    else:
        print(f"No changes in {filename}")

if __name__ == "__main__":
    files = [
        "tbutton.go", "tcheckbox.go", "tframe.go", "tradiobutton.go",
        "tinputline.go", "thistory.go", "tlistviewer.go", "tdialog.go",
        "tmemo.go", "toutline.go", "tlabel.go", "tstatictext.go",
        "tscroller.go", "tdesktop.go", "tindicator.go", "tscrollbar.go",
        "tmenubar.go", "tstatusline.go"
    ]
    
    for f in files:
        try:
            remove_getpalette(f)
        except Exception as e:
            print(f"Error processing {f}: {e}")