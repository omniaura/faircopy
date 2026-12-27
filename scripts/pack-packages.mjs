#!/usr/bin/env node
// Packs every public workspace package at the same version into release/,
// replacing workspace:* deps with the release version in each tarball and
// restoring the manifests after.
//
// This script never talks to npm. The Release workflow uploads release/ to a
// separate job, the only one that can get an npm credential, which stages the
// tarballs for a maintainer to approve. release/packages.txt lists them as
// "name version tarball", dependencies first, so they can be approved in order.
//
// With no argument it packs the version the workspace packages already declare
// (the Release workflow's `resume` mode uses this after a failed release).
import { execFileSync } from 'child_process'
import { mkdirSync, rmSync, writeFileSync } from 'fs'
import { join, resolve } from 'path'
import { listPublicPackages, lockstepVersion } from './workspace-packages.mjs'

const outDir = resolve('release')
const allPackages = listPublicPackages()
const declaredVersion = lockstepVersion(allPackages)
const version = process.argv[2] || declaredVersion
if (version !== declaredVersion) {
  console.error(`Refusing to pack ${version}: the workspace packages declare ${declaredVersion}.`)
  process.exit(1)
}

const replaceWorkspace = (deps) => {
  if (!deps) return deps
  return Object.fromEntries(
    Object.entries(deps).map(([k, v]) => [k, v.startsWith('workspace:') ? version : v])
  )
}

const getWorkspaceDeps = (pkg, packageNames) => {
  const deps = {
    ...pkg.dependencies,
    ...pkg.peerDependencies,
    ...pkg.optionalDependencies,
  }

  return Object.entries(deps)
    .filter(([name, range]) => (
      typeof range === 'string' && range.startsWith('workspace:') && packageNames.has(name)
    ))
    .map(([name]) => name)
    .sort()
}

const sortDependenciesFirst = (packages) => {
  const packageNames = new Set(packages.map(pkg => pkg.name))
  const packageByName = new Map(packages.map(pkg => [pkg.name, pkg]))
  const sorted = []
  const visiting = new Set()
  const visited = new Set()

  const visit = (pkg, path = []) => {
    if (visited.has(pkg.name)) return
    if (visiting.has(pkg.name)) {
      throw new Error(`Workspace dependency cycle detected: ${[...path, pkg.name].join(' -> ')}`)
    }

    visiting.add(pkg.name)
    for (const depName of getWorkspaceDeps(pkg.manifest, packageNames)) {
      visit(packageByName.get(depName), [...path, pkg.name])
    }
    visiting.delete(pkg.name)
    visited.add(pkg.name)
    sorted.push(pkg)
  }

  for (const pkg of packages) visit(pkg)
  return sorted
}

// `pnpm build` has already built every package, so no package script runs here.
const packPackage = (dir) => {
  const stdout = execFileSync(
    'npm',
    ['pack', '--json', '--ignore-scripts', '--pack-destination', outDir],
    { cwd: join('packages', dir), encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] },
  )
  return JSON.parse(stdout)[0].filename
}

rmSync(outDir, { recursive: true, force: true })
mkdirSync(outDir)

const lines = []
for (const { dir, manifest: pkg, name, original, pkgPath } of sortDependenciesFirst(allPackages)) {
  const patched = {
    ...pkg,
    dependencies: replaceWorkspace(pkg.dependencies),
    peerDependencies: replaceWorkspace(pkg.peerDependencies),
    optionalDependencies: replaceWorkspace(pkg.optionalDependencies),
  }

  writeFileSync(pkgPath, JSON.stringify(patched, null, 2) + '\n')
  try {
    const tarball = packPackage(dir)
    lines.push(`${name} ${version} ${tarball}`)
    console.log(`Packed ${name}@${version}`)
  } catch (error) {
    console.error(`Failed to pack packages/${dir}: ${error.message}`)
    process.exitCode = 1
    break
  } finally {
    writeFileSync(pkgPath, original)
  }
}

// Written last and only when every package packed, so a partial set is never staged.
if (!process.exitCode) {
  writeFileSync(join(outDir, 'packages.txt'), lines.join('\n') + '\n')
  console.log(`Packed ${lines.length} faircopy packages at ${version}.`)
}
