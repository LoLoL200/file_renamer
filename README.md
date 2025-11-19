# file_renamer

`file_renamer` is a simple command-line utility written in Go for batch renaming files.  
It allows you to rename many files at once based on configuration rules or naming templates.

---

## Features

- Batch rename multiple files in a single run  
- Configuration-based renaming (config file located in the `config` directory)  
- Optional recursive directory scanning (depending on implementation)  
- Minimalistic and easy-to-use CLI  
- Includes test files in the `test_files` folder for verifying behavior

---

## How It Works

1. **Configuration**  
   The tool reads renaming rules from a configuration file located in the `config` directory.  
   The config may include naming patterns, prefixes, suffixes, masks, or recursive mode.

2. **Execution**  
   On startup, the utility scans the target directory (and optionally subdirectories), collects files, and applies the defined rules to generate new filenames.

3. **Renaming**  
   Once the new names are determined, the utility renames the files accordingly.  
   If implemented, a “dry-run” mode can show the planned changes without modifying anything.

4. **Testing**  
   The `test_files` directory contains example files for testing renaming logic.

---

## Installation

### 1. Clone the repository
```bash
git clone https://github.com/LoLoL200/file_renamer.git
cd file_renamer
