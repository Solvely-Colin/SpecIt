#!/usr/bin/env node

const fs = require("fs");
const path = require("path");
const https = require("https");
const http = require("http");

const pkg = require("./package.json");
const version = pkg.version;

const REPO = "Solvely-Colin/SpecIt";
const BIN_DIR = path.join(__dirname, "bin");
const BIN_PATH = path.join(BIN_DIR, process.platform === "win32" ? "specit.exe" : "specit");

function getPlatformSuffix() {
  const platform = process.platform;
  const arch = process.arch;

  const map = {
    "linux-x64": "linux-amd64",
    "linux-arm64": "linux-arm64",
    "darwin-x64": "darwin-amd64",
    "darwin-arm64": "darwin-arm64",
    "win32-x64": "windows-amd64.exe",
  };

  const key = `${platform}-${arch}`;
  const suffix = map[key];

  if (!suffix) {
    console.error(`Unsupported platform: ${key}`);
    console.error("Install from source: go install github.com/Solvely-Colin/specit@latest");
    process.exit(1);
  }

  return suffix;
}

function download(url) {
  return new Promise((resolve, reject) => {
    const client = url.startsWith("https") ? https : http;
    client.get(url, { headers: { "User-Agent": "specit-cli-npm" } }, (res) => {
      if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
        return download(res.headers.location).then(resolve).catch(reject);
      }
      if (res.statusCode !== 200) {
        return reject(new Error(`Download failed: HTTP ${res.statusCode} from ${url}`));
      }
      const chunks = [];
      res.on("data", (chunk) => chunks.push(chunk));
      res.on("end", () => resolve(Buffer.concat(chunks)));
      res.on("error", reject);
    }).on("error", reject);
  });
}

async function main() {
  const suffix = getPlatformSuffix();
  const url = `https://github.com/${REPO}/releases/download/v${version}/specit-${suffix}`;

  console.log(`Downloading specit v${version} for ${process.platform}/${process.arch}...`);

  try {
    const data = await download(url);

    fs.mkdirSync(BIN_DIR, { recursive: true });
    fs.writeFileSync(BIN_PATH, data);
    fs.chmodSync(BIN_PATH, 0o755);

    console.log(`Installed specit to ${BIN_PATH}`);
  } catch (err) {
    console.error(`Failed to download specit: ${err.message}`);
    console.error(`URL: ${url}`);
    console.error("");
    console.error("Alternative install methods:");
    console.error("  go install github.com/Solvely-Colin/specit@latest");
    console.error(`  https://github.com/${REPO}/releases/tag/v${version}`);
    process.exit(1);
  }
}

main();
