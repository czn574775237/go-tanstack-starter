---
name: go-tanstack-starter GitHub Pages
description: Engineering datasheet for a one-binary, one-port web starter.
colors:
  paper: "#f2f4f2"
  paper-raised: "#fbfcfa"
  ink: "#10191b"
  ink-soft: "#3c4a4c"
  rule: "#b9c3c2"
  rule-soft: "#d9dfdc"
  signal: "#00aebd"
  signal-deep: "#006a75"
  signal-tint: "#cdeef0"
typography:
  display:
    fontFamily: "Archivo, Helvetica Neue, Arial, sans-serif"
    fontSize: "clamp(2.75rem, 5.2vw, 4.75rem)"
    fontWeight: 700
    lineHeight: 0.96
    letterSpacing: "-0.035em"
  body:
    fontFamily: "Archivo, Helvetica Neue, Arial, sans-serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Chivo Mono, ui-monospace, SFMono-Regular, Menlo, monospace"
    fontSize: "11px"
    fontWeight: 700
    lineHeight: 1.5
    letterSpacing: "0.08em"
rounded:
  none: "0px"
spacing:
  xs: "8px"
  sm: "12px"
  md: "18px"
  lg: "26px"
  xl: "68px"
components:
  button-primary:
    backgroundColor: "{colors.signal}"
    textColor: "{colors.ink}"
    rounded: "{rounded.none}"
    padding: "0 18px"
  button-primary-hover:
    backgroundColor: "{colors.signal-deep}"
    textColor: "{colors.paper-raised}"
    rounded: "{rounded.none}"
    padding: "0 18px"
  button-secondary:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    rounded: "{rounded.none}"
    padding: "0"
---

# Design System: go-tanstack-starter GitHub Pages

## Overview

**Creative North Star: "The Drawing Sheet."** The site is a datasheet, not a storefront. A cool technical-paper ground carries ink-black rules, coordinate labels, a measured signal path, and a compact specification block. Every visual element is either information or the one live signal.

The reader arrives from GitHub and needs two facts in one viewport: this is a single Go binary behind a single public port, and the bun-based quickstart is one click away. Proof is shown as pinned versions and build results, not adjectives. Decoration is removed rather than softened: no cards, no gradients, no glass, no eyebrow above a heading.

**Key Characteristics:**
- Paper ground with hairline ink rules and a 55 / 40 modular grid.
- One cyan signal, used only for the active one-port route and the Quickstart action.
- Monospace for coordinates, labels, commands, and measured values; Archivo for the title and prose.
- Every section reads as a row of a specification sheet.

## Colors

**The One Signal Rule.** Cyan appears only on the live route and the primary action; everything else is paper, ink, or rule.

### Primary
- **Signal Cyan** (#00aebd): Fill of the Quickstart button and stroke marker of the active browser-to-SPA route.
- **Signal Deep** (#006a75): Border, hover fill, and text/stroke on paper where cyan must clear 4.5:1.

### Neutral
- **Technical Paper** (#f2f4f2): Page ground.
- **Raised Paper** (#fbfcfa): Diagram and code-block surfaces.
- **Ink** (#10191b): Headings, rules, primary text, and focus rings.
- **Ink Soft** (#3c4a4c): Secondary text, notes, and table labels.
- **Rule** (#b9c3c2): Hairlines and table dividers.
- **Rule Soft** (#d9dfdc): Diagram grid only.
- **Signal Tint** (#cdeef0): Text selection background.

## Typography

**Display Font:** Archivo (self-hosted variable WOFF2, latin + latin-ext)
**Body Font:** Archivo
**Label/Mono Font:** Chivo Mono (self-hosted variable WOFF2, latin + latin-ext)

**Character:** Archivo gives the title a squared, engineered voice without a system fallback; Chivo Mono carries coordinates and commands at a scale that stays legible in a diagram. Tracking never goes below -0.04em.

### Hierarchy
- **Display** (700, clamp(2.75rem, 5.2vw, 4.75rem), 0.96, -0.035em): Page title only.
- **Headline** (700, clamp(1.85rem, 3vw, 2.65rem), 1.05, -0.025em): Section headings.
- **Body** (400, 16px, 1.5): Prose; line length stays under 75ch.
- **Label** (700 mono, 11px, 0.08em, uppercase): Region heads, coordinates, table labels.
- **Value** (700 mono, 13px): Diagram values and measured figures.

## Layout

A single 1480px sheet with `clamp(20px, 4vw, 64px)` side gutters. Masthead and title rows sit on full-width rules. The first viewport splits into 55% signal diagram and 40% specification block with the remaining 5% as gutter. Below, sections are full-width rows separated by 2px ink rules; the quickstart uses two equal columns and collapses to one at 900px. The compact diagram replaces the wide one at 900px. At 520px the document metadata, spec table, and document-index rows tighten but keep the same reading order.

## Elevation & Depth

No shadows. Depth comes from paper-versus-raised-paper surfaces and hairline or 2px ink rules. The active route uses a 3px cyan stroke against 1.6px ink routes; no glow, backdrop-filter, or radial halo.

## Shapes

All radii are 0. Boxes are rectangles with 1.2px ink strokes, the process box at 2px, the optional trace box dashed, and the embedded-SPA box a 2px deep-cyan stroke. Arrowheads are drawn SVG markers in one consistent geometry. No pills, no rounded containers.

## Components

### Buttons
- **Shape:** Rectangular, 0px radius, 1px border.
- **Primary:** Signal Cyan fill, Ink text, `0 18px` padding, 56px minimum height, uppercase 13px mono with 0.1em tracking; hover fills Signal Deep with Raised Paper text.
- **Secondary:** Inline text link with underline and drawn arrow; no container.
- **Focus:** 2px ink outline at 3px offset.

### Diagram
- **Shape:** Full-width SVG on a faint 26px measuring grid with coordinate labels at each edge.
- **Routes:** Cyan for the live one-port route; ink for datastore and API; dashed ink for optional tracing.
- **Motion:** One 620ms route trace with exponential ease-out, disabled under reduced motion.

### Spec and gate tables
- **Shape:** Hairline row dividers, no outer card, each row a label/value pair.
- **Type:** Uppercase 11px mono labels; values 15px semibold with 11px mono qualifiers.

### Copy control
- **Shape:** Underlined uppercase mono text button in the code-block bar.
- **States:** Hover changes to Signal Deep; after copy it reads "Copied" and is disabled for 1.6s.

## Do's and Don'ts

### Do:
- **Do** keep the cyan signal to the active route and Quickstart action.
- **Do** label measured values with their source gate and show the Laravel Go beta explicitly.
- **Do** keep all core content readable with JavaScript disabled; the copy buttons are the only enhancement.

### Don't:
- **Don't** add a kicker above a heading, gradient text, glass, icon cards, or blurred decoration.
- **Don't** use a system display face or reintroduce a second accent hue.
- **Don't** make the diagram a picture of a product UI; it is a signal path with coordinates.
