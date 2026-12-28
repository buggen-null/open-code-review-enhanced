// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

"use strict";
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { validateReleaseVersion } = require("../release-version.js");
const root = path.resolve(__dirname, "../..");
const manifest = require(path.join(root, "package.json"));
const platforms = fs.readdirSync(path.join(root, "npm")).map(name =>
  require(path.join(root, "npm", name, "package.json")));
const workflow = fs.readFileSync(path.join(root, ".github/workflows/release.yml"), "utf8");
validateReleaseVersion(manifest.version, manifest, platforms);
for (const version of ["2.1.2", "2.1.2-test", "2.1.3-upstream.1.0.0", "02.1.3-upstream.1.14.14"]) {
  assert.throws(() => validateReleaseVersion(version, manifest, platforms));
}
const clone = value => JSON.parse(JSON.stringify(value));
const wrongDependency = clone(manifest);
wrongDependency.optionalDependencies[platforms[0].name] = "0.0.0";
assert.throws(() => validateReleaseVersion(manifest.version, wrongDependency, platforms));
const wrongPlatform = clone(platforms);
wrongPlatform[0].publishConfig.tag = "latest";
assert.throws(() => validateReleaseVersion(manifest.version, manifest, wrongPlatform));
assert.equal(platforms.length, 6);
const hostedRunner = "github.repository == 'buggen-null/open-code-review-enhanced' && 'ubuntu-latest'";
assert.equal(workflow.split(hostedRunner).length - 1, 2);
assert.ok(workflow.includes('NOTES_FILE="docs/release-notes-${CURRENT_TAG#v}.md"'));
assert.ok(workflow.includes("if: env.NODE_AUTH_TOKEN != ''"));
assert.equal((workflow.match(/npm publish.*--tag upstream/g) || []).length, 2);
assert.equal(manifest.version, "2.1.7-upstream.1.14.14");
const notes = `docs/release-notes-${manifest.version}.md`;
assert.ok(manifest.files.includes(notes) && fs.existsSync(path.join(root, notes)));
assert.ok(workflow.includes('node scripts/release-version.js "${GITHUB_REF_NAME#v}"'));
assert.ok(workflow.indexOf("Validate upstream release version") < workflow.indexOf("Publish platform packages"));
assert.match(workflow, /secrets\.NPM_TOKEN/);
assert.match(workflow, /Test POSIX installer permissions/);
console.log("PASS upstream release version, platform consistency, channel and authentication contracts");
