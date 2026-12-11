<p align="center">
  <img src="extension/resources/NKK.png" alt="NKK logo" width="180">
</p>

<h1 align="center">NKK — Project Assessment Format</h1>

<p align="center"><strong>Developed by XLK | Version 0.2.0</strong></p>

<p align="center"><code>GO</code> · <code>XLK 99.9</code> · <code>CHARLIE</code> · <code>PRIVATE DEVELOPMENT</code></p>

---

## About NKK

NKK is a lightweight, structured document format developed by XLK to establish, organize and assess software projects.

It provides developers with a centralized method of declaring project information, programming languages, development rules, technical requirements, restrictions, security standards and objectives without requiring unnecessarily complicated documentation systems.

NKK is neither a programming language nor a general-purpose scripting language. It is a specialized project assessment format supported by a native Go processing engine and a Visual Studio Code extension.

## Supported Formats

NKK consists of two document classifications operating under the same specification.

| Logo | Format | Classification | Intended Purpose |
|:---:|---|---|---|
| <img src="extension/resources/NKK.png" alt="NKK" width="40"> | `.nkk` | Standard | Complete project specifications and assessments. |
| <img src="extension/resources/NKT.png" alt="NKT" width="40"> | `.nkt` | Compact | Smaller projects, utilities, libraries and programs. |

NKT is the compact counterpart of NKK, providing a simplified structure for projects that do not require extensive documentation.

### <img src="extension/resources/NKK.png" alt="" width="22"> NKK Standard

```text
<NKK>

$Project:{

    Name: Example
    Developer: XLK
    Version: 1.0
    License: XLK 99.9/Charlie

}

$Languages:{

    Primary: Go

}

$Rules:{

    / Maintain a lightweight architecture.
    / Avoid unnecessary dependencies.

}

$Requirements:{

    Platform: Windows, Linux
    Dependencies: None

}

$Objectives:{

    / Establish clear development standards.
    / Maintain consistent project documentation.

}

</NKK>
```

### <img src="extension/resources/NKT.png" alt="" width="22"> NKT Compact

```text
<NKT>

$Name: Example
$Developer: XLK
$Version: 1.0
$Language: Go

$Rules:

    / Maintain simplicity.
    / Avoid unnecessary dependencies.

</NKT>
```

## Capabilities

- Structured project declarations.
- Programming language declarations.
- Repository assessment.
- Development rules and restrictions.
- Custom project sections.
- Document validation.
- Document formatting.
- Required-file verification.
- Programming language detection.
- Markdown, JSON and plain-text exporting.
- Visual Studio Code integration.
- Dedicated NKK and NKT file identities.
- Syntax highlighting and reusable document templates.

## Commands

| Command | Purpose |
|---|---|
| `nkk init [file]` | Create a new `.nkk` or `.nkt` document. |
| `nkk read <file>` | Print a document. |
| `nkk validate <file>` | Check a document's structure and required fields. |
| `nkk assess <file>` | Assess the project folder around a document. |
| `nkk enforce <file>` | Run only the `$Enforce` checks; fails unless every check passes. |
| `nkk format <file>` | Print a document in its standard layout. |
| `nkk export <file> <md\|json\|txt\|nkk\|nkt> [destination]` | Export a document; existing files are never overwritten. |

All commands accept both `.nkk` and `.nkt` documents.

## Branding

NKK uses one flame mark in two colors, one per format.

| Mark | Color | Represents | File |
|:---:|---|---|---|
| <img src="extension/resources/NKK.png" alt="NKK" width="56"> | Red `#AC0000` | NKK — primary mark and `.nkk` Standard documents | `extension/resources/NKK.png` |
| <img src="extension/resources/NKT.png" alt="NKT" width="56"> | Cyan `#00C8FF` | `.nkt` Compact documents | `extension/resources/NKT.png` |

Both are 1000 × 1000 PNGs with transparent backgrounds. The Visual Studio Code extension uses the red mark as its icon and gives `.nkk` and `.nkt` files their matching file icons.

## Architecture

NKK's processing engine is written entirely in Go. Visual Studio Code integration utilizes a lightweight JavaScript interface, with JSON configuration files defining editor behavior and syntax recognition.

The core engine is designed to operate independently without external Go dependencies, mandatory accounts, cloud infrastructure or telemetry.

## Development Status

NKK is currently undergoing private development and internal testing.

The software, its specification, implementation and associated tooling remain subject to modification before an official release.

## Download & Availability

**Downloads are currently restricted.**

NKK is unavailable for public installation, distribution or download at this time.

Access to development builds may only be granted through explicit authorization from XLK. No public release date has been established.

## Contributions

NKK does not currently accept unsolicited external contributions.

Individuals interested in contributing must receive authorization from XLK before accessing, modifying or submitting protected project materials.

Refer to [CONTRIBUTING.md](CONTRIBUTING.md) for further information.

## Licensing

NKK is protected under the **XLK License 99.9 — Sector Charlie, Revision C-0001**.

Unauthorized access, reproduction, modification, utilization and distribution of protected source code are prohibited under the applicable license terms and law.

Public visibility of any project material does not independently grant permission to reproduce or utilize its protected contents.

Refer to [LICENSE.md](LICENSE.md) for the complete licensing conditions.

> "Unapproved use of code in this Repo can & will lead to legal action, don't believe us? Try it."

## About XLK

XLK — License & Secret Code Agency — is an independent code assembly focused on security, cyber intelligence, software engineering and intellectual property protection.

XLK operates privately and publishes selected technologies, specifications and utilities at its own discretion.

Information concerning its membership, internal organization and confidential operations remains undisclosed.

---

**NKK — Developed and maintained by XLK.**

All rights reserved under the applicable XLK licensing conditions.