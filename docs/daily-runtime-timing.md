# Daily stage timing
The Linux morning pipeline writes a TSV under run_evidence/runtime/daily.tsv containing external stage names, elapsed whole seconds and exit codes. No credentials or complete arguments are retained. Existing failure handling is preserved. The report identifies bottlenecks but does not itself reduce runtime; no measurement until a full run.
