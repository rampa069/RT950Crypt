# RT-950 Firmware Encryption/Decryption Tool

A command-line tool for encrypting and decrypting RT-950 radio firmware files.

## Credits

This tool is a Go port of the original web-based HTML/JavaScript implementation by **nicsure**.
- Original tool: https://nicsure.github.io/950Crypt/

## Why a CLI Version?

This command-line version was created to enable integration into development pipelines and automated workflows. While the original HTML version works great for manual processing in a web browser, a compiled CLI tool offers several advantages:

- **CI/CD Integration**: Can be used in automated build and deployment pipelines
- **Batch Processing**: Process multiple files using shell scripts
- **No Browser Required**: Works on headless servers and containers
- **Cross-Platform**: Single binary for each platform (Linux, macOS, Windows)
- **Faster**: Native compiled code runs faster than JavaScript
- **Scriptable**: Easy to integrate with other tools and workflows

## How It Works

The RT-950 firmware uses a custom XOR-based encryption scheme:

1. **Key Extraction**: Reads 16 bytes from offset `0x400` in the firmware file as the base key
2. **Key Expansion**: Expands the 16-byte base key into a 128-byte key using bit rotation:
   - First 8 bytes of each 16-byte block: left rotate by 1 bit
   - Last 8 bytes of each block: right rotate by 1 bit
3. **XOR Processing**: Starting at offset `0x800`, each byte is XORed with the corresponding key byte (using modulo 128 for key index)
4. **Special Byte Handling**: Bytes with values `0x00` and `0xFF` are skipped both before and after XOR operation

Since XOR is a reversible operation, the same tool works for both encryption and decryption.

## Building from Source

### Prerequisites

- Go 1.16 or later

### Build for Current Platform

```bash
go build -o rt950crypt
```

### Build for Multiple Platforms

Use the provided build script to generate binaries for all supported platforms:

```bash
./build.sh
```

This will create binaries in the `dist/` directory:
- `dist/rt950crypt-darwin-amd64` - macOS Intel
- `dist/rt950crypt-darwin-arm64` - macOS Apple Silicon
- `dist/rt950crypt-linux-amd64` - Linux 64-bit
- `dist/rt950crypt-linux-arm64` - Linux ARM 64-bit
- `dist/rt950crypt-windows-amd64.exe` - Windows 64-bit

## Creating Releases

This project includes a GitHub Actions workflow that automatically builds and publishes releases when you create a new tag.

### Automatic Release Process

1. **Create and push a version tag:**
   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

2. **GitHub Actions will automatically:**
   - Build binaries for all supported platforms
   - Generate SHA-256 checksums
   - Create a GitHub Release
   - Upload all binaries and checksums as release assets

### Manual Release

If you prefer to create releases manually:

```bash
# Build all binaries
./build.sh

# Create a GitHub release manually and upload files from dist/
gh release create v1.0.0 dist/* --title "Release v1.0.0" --notes "Release notes here"
```

### Version Tagging Convention

- Use semantic versioning: `vMAJOR.MINOR.PATCH`
- Examples: `v1.0.0`, `v1.2.3`, `v2.0.0-beta.1`

## Usage

```bash
rt950crypt <input-file> <output-file>
```

### Examples

**Decrypt a firmware file:**
```bash
./rt950crypt firmware.btf firmware.bin
```

**Encrypt a firmware file:**
```bash
./rt950crypt firmware.bin firmware.btf
```

**Using in a pipeline:**
```bash
# Download, decrypt, modify, re-encrypt
curl -O https://example.com/firmware.btf
./rt950crypt firmware.btf firmware.bin
# ... modify firmware.bin ...
./rt950crypt firmware.bin firmware-modified.btf
```

## File Format Requirements

- Minimum file size: 2048 bytes (0x800)
- Base key location: offset 0x400 (16 bytes)
- Encrypted data starts at: offset 0x800

## Error Handling

The tool will exit with an error if:
- Input file cannot be read
- File is smaller than 0x800 bytes
- Output file cannot be written

## License

This port maintains the spirit of the original tool. Please refer to the original author's repository for licensing information.

## Contributing

Contributions are welcome! Please ensure that any changes maintain compatibility with the original algorithm.

## See Also

- Original web tool: https://nicsure.github.io/950Crypt/
- RT-950 Radio information: [Add relevant links if available]
