# INJECTOR

## Description

Injector is a Go program that merges two binary Go executables into one.

- Is the student able to explain clearly how his program works?

The program works by taking two go binary executable's paths from arguments then creates a wrapper go program that embeds the two files and uses go-memexec package to load them into memory and execute them. It then compiles the new program into binary executable.

- Is the student able to explain clearly how we can merge 2 programs?

The Two programs are merged by wrapping whem in a new binary executable that takes the first two binaries and executes them from memory.

## Requirements

- Go 1.16 or higher
- Make (recommended for easier build process)

## Getting Started

### Installation

1. Clone the repository:

```sh
git clone https://learn.zone01dakar.sn/git/sbadiane/injector.git
cd injector
```

2. Install dependencies:

```sh
go mod download
```

## Building and Running

### Using Makefile (Recommended)

The project includes a Makefile to simplify the build and execution process:

- `make` or `make all`: Builds the test binaries and runs the injector (default target)
- `make build`: Creates the test binary files (`01` and `hello`)
- `make run`: Runs the injector with the default test binaries
- `make clean`: Removes the generated binary files

Example:
```sh
make
```

### Manual Usage

1. First, create two binary files to merge:

```sh
chmod +x createBin.sh
sh createBin.sh
```

2. Then run the injector with the two binaries:

```sh
go run . <path_to_bin1> <path_to_bin2>
```

Example with the test binaries:
```sh
go run . 01 hello
```

To create your own binaries make a `.go` file and put whatever inside.

Example:

```go
package main

import "fmt"

func main() {
	fmt.Println("01")
}
```

Compile:

```sh
go build -o <bin_filename> <go_file>
```

Binary outputs:

```sh
$ ./bin
01
$ ./hello
Hello, World!
```

Move the files to the root directory:

```sh
mv bin1 ../bin
mv bin2 ../hello
```

To combine 2 binaries run:

```sh
go run . bin hello
```

Run first binary again:

```sh
$ ./bin
01
Hello, world!
```