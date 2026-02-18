# Contestinator

A CLI tool for practicing Codeforces problems with a timer and TUI interface.

## Features

- Random problem selection from Codeforces based on rating range
- Interactive TUI with BubbleTea showing timer and submission status
- Automatic browser opening with problem pages in separate tabs
- Beautiful folder structure with C++ solution templates
- Configurable username and base path
- Colored status indicators (solved/attempted/pending)

## Installation

```bash
go install github.com/pynhu/contestinator@latest
```

Or build from source:

```bash
git clone https://github.com/pynhu/contestinator.git
cd contestinator
go build -o contestinator .
```

## Usage

### Configure your Codeforces username and base path

```bash
contestinator config --username <your-codeforces-handle> --base-path ~/codeforces_practice
```

View current config:

```bash
contestinator config --show
```

### Start a practice session

```bash
contestinator practice --rating 800-1200 --time 60
```

Options:
- `--rating, -r`: Rating range (e.g., `800-1200`) - required
- `--time, -t`: Practice time in minutes (default: 60)
- `--problems, -n`: Number of problems to select (default: 5)

Example with custom problems:

```bash
contestinator practice --rating 1000-1400 --time 90 -n 3
```

## Output

When you start a practice session:

```
Contest: silent-wave-1847
Contest folder: ~/codeforces_practice/silent-wave-1847
Problems:
  1. Sum of Three (800) - https://codeforces.com/problemset/problem/1741/A
  2. Queue at School (1200) - https://codeforces.com/problemset/problem/266/B
  3. Divisibility Problem (800) - https://codeforces.com/problemset/problem/1328/A

✓ Opened all problems in browser tabs

Time: 60 minutes
Starting TUI...
```

## TUI Interface

The TUI shows:
- Contest name
- List of problems with rating and URL
- Timer countdown
- Status per problem (color-coded):
  - ✓ Green: Solved
  - ◐ Yellow: Attempted (submitted but not accepted)
  - ○ Gray: Pending (not attempted)
- Summary: Solved / Attempted / Pending counts

Press `ESC` or `Ctrl+C` to exit.

## Folder Structure

```
~/codeforces_practice/
└── silent-wave-1847/
    ├── Sum_of_Three/
    │   ├── solution.cpp    # C++ template
    │   └── input.txt      # Sample input
    ├── Queue_at_School/
    │   ├── solution.cpp
    │   └── input.txt
    └── Divisibility_Problem/
        ├── solution.cpp
        └── input.txt
```

## C++ Template

```cpp
#include <bits/stdc++.h>
using namespace std;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    
    freopen("input.txt", "r", stdin);
    
    return 0;
}
```

## Tech Stack

- **Go** - Programming language
- **Cobra** - CLI framework
- **BubbleTea** - TUI framework
- **Viper** - Configuration management
- **Haikunator** - Contest name generation

## License

MIT
