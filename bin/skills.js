#!/usr/bin/env node

"use strict";

const { execFileSync } = require("child_process");
const path = require("path");

const platform = process.platform;
const arch = process.arch;

let binaryName;
if (platform === "linux" && arch === "x64") {
  binaryName = "skills-linux-amd64";
} else if (platform === "darwin" && arch === "arm64") {
  binaryName = "skills-darwin-arm64";
} else if (platform === "win32" && arch === "x64") {
  binaryName = "skills-windows-amd64.exe";
} else {
  process.stderr.write(
    `Unsupported platform: ${platform}/${arch}\n` +
      `Supported: linux/x64, darwin/arm64, win32/x64\n`
  );
  process.exit(1);
}

const binaryPath = path.join(__dirname, binaryName);

try {
  execFileSync(binaryPath, ["install"], { stdio: "inherit" });
} catch (err) {
  process.exit(err.status ?? 1);
}
