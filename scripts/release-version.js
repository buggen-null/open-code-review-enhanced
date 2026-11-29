// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

"use strict";

const fs = require("fs");
const path = require("path");

function validateReleaseVersion(version, manifest, platforms) {
  const upstream = manifest.ocrConfig.upstream.version;
  const core = "(0|[1-9][0-9]*)";
  if (!new RegExp(`^${core}\\.${core}\\.${core}-upstream\\.${upstream.replace(/\./g, "\\.")}$`).test(version)) {
    throw new Error(`Release must use <major>.<minor>.<patch>-upstream.${upstream}`);
  }
  for (const pkg of [manifest, ...platforms]) {
    if (pkg.version !== version || pkg.publishConfig.tag !== "upstream") {
      throw new Error(`Version or npm tag mismatch for ${pkg.name}`);
    }
  }
  for (const [name, dependencyVersion] of Object.entries(manifest.optionalDependencies)) {
    if (dependencyVersion !== version || !platforms.some(pkg => pkg.name === name)) {
      throw new Error(`Platform dependency mismatch for ${name}`);
    }
  }
}

if (require.main === module) {
  const root = path.resolve(__dirname, "..");
  const manifest = require(path.join(root, "package.json"));
  const platforms = fs.readdirSync(path.join(root, "npm")).map(name =>
    require(path.join(root, "npm", name, "package.json")));
  validateReleaseVersion(process.argv[2] || manifest.version, manifest, platforms);
  console.log(`Validated upstream release ${manifest.version}`);
}

module.exports = { validateReleaseVersion };
