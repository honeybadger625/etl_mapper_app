# ETL Mapper App Learning Project

## Learning Rules

-   Concepts first
-   Documentation before solutions
-   Hints before answers
-   Small checkpoints
-   Code reviews when requested
-   Full solutions only when explicitly requested

------------------------------------------------------------------------

# Project Vision

Import ETL file → Parse components → Generate visual lineage map → Use
icons/logos → Allow manual edits → Save maps to catalog

------------------------------------------------------------------------

# Phase 1 -- Basic Go Web App

## Goal

Create a Go web application that renders a homepage.

### Study

-   net/http
-   HTML templates

### Milestone

Create a homepage titled:

ETL Mapper

### Deliverable

-   Local web app running
-   First GitHub commit

------------------------------------------------------------------------

# Phase 2 -- Import File

## Goal

Allow upload of a CSV file describing an ETL flow.

### Example CSV

FlowName,Source,Ingest,Transform,Storage,Consume Sales ETL,Excel
File,Python Script,Pandas,Oracle DB,Apache Superset

### Key Concepts

-   File uploads
-   CSV parsing
-   Validation

### Deliverable

Upload a CSV and display its contents.

------------------------------------------------------------------------

# Phase 3 -- Convert File Data into Go Structs

## Goal

Transform CSV rows into Go structs.

### Mental Model

CSV Row → ETLFlow Struct → HTML Template

### Study

-   Structs
-   Slices
-   encoding/csv

### Deliverable

Display parsed ETL data on a page.

------------------------------------------------------------------------

# Phase 4 -- Visual Diagram

## Goal

Convert ETL data into a visual flow diagram.

### Initial Version

Source → Ingest → Transform → Storage → Consume

### Future Technologies

-   React Flow
-   Cytoscape.js

### Deliverable

Render a visual ETL flow.

------------------------------------------------------------------------

# Phase 5 -- Icons and Logos

## Goal

Display meaningful icons for ETL components.

### Examples

-   Excel → Microsoft Excel logo
-   Oracle → Oracle logo
-   Python → Python logo
-   Superset → Superset logo
-   API → Globe icon

### Design Hint

Create an icon mapping layer:

Component → Icon

### Deliverable

Nodes display appropriate icons.

------------------------------------------------------------------------

# Phase 6 -- Interactive Editing

## Goal

Allow users to modify diagrams.

### Features

-   Add nodes
-   Add connectors
-   Remove connectors
-   Edit labels
-   Move nodes

### Deliverable

Interactive ETL diagram editor.

------------------------------------------------------------------------

# Phase 7 -- Component Details

## Goal

Display metadata when a node is selected.

### Example

Oracle Database

-   Description
-   Owner
-   Environment
-   Notes

### Deliverable

Side panel or details window.

------------------------------------------------------------------------

# Phase 8 -- Save to Catalog

## Goal

Store ETL maps for later viewing.

### Technology

SQLite

### Catalog Example

-   Sales ETL
-   Customer ETL
-   Inventory ETL

### Deliverable

Saved diagrams viewable later.

------------------------------------------------------------------------

# Phase 9 -- Enhanced Lineage Features

## Future Ideas

-   Impact analysis
-   Search
-   Tags
-   Categories
-   Ownership
-   Dependency tracking
-   Version history

------------------------------------------------------------------------

# GitHub Workflow

For each phase:

1.  Implement feature
2.  Test feature
3.  Commit changes
4.  Push to GitHub
5.  Review lessons learned

------------------------------------------------------------------------

# Immediate Next Step

Build a Go web application that serves a homepage called:

ETL Mapper

Push the first working version to GitHub.
