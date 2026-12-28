
# wordfreq

A tool to count words from stdin or file.


## Installation

To install, either install directly with the URL:

```
go install github.com/tucanofasano/wordfreq@latest
```

Or clone the repository and install from there:

```
git clone https://github.com/tucanofasano/wordfreq.git
cd wordfreq
go install
```

From here, make sure to put `~/go/bin` (or your go bin directory) in the `$PATH`.

If you want to build in a contained binary:

```
git clone https://github.com/tucanofasano/wordfreq.git
cd wordfreq
go build
```


## Usage

```
wordfreq [-n N] [file]
```

`-n N`: Number of words shown (default 10).

`file`: File path which is used as input (rather than stdin)


## Examples

```
wordfreq -n 5 book.txt

cat book.txt | wordfreq

echo "a a a b b c" | wordfreq -n 2
# output:
a : 3
b : 2
```

## Specifics

### Words

A word is defined as follows:

- A contiguous sequence of characters that are alphanumeric, or `'_-`

- Case insensitive (shows as lower case)

- The characters `'-` are trimmed at the start and end of the word

- Non empty


### Ordering

The words are ordered first by the amount in which they appear, and then in alphabetical order.


## Requirements

Requires Go 1.27 or later.


## License

MIT, see `LICENSE`
