# Quickstart: Topology Sample Data Enhancement

**Feature**: 006-topology-sample-data  
**Date**: 2026-05-23  
**Audience**: End users (database analysts, data scientists, business users)

---

## What This Feature Does

When you ask the AI a question like "show all published articles," the system now **learns actual data from your database** to generate more accurate SQL. Specifically, it:

1. **Discovers enum values** — Collects distinct values from columns like `status`, `type`, `role` so the AI knows the exact values to use in `WHERE` clauses
2. **Samples representative rows** — Retrieves a small number of rows from each table to help the AI understand data patterns (date formats, ID structures, naming conventions)
3. **Protects sensitive data** — Automatically detects and masks or excludes columns containing PII (emails, phone numbers, SSNs, credit cards)

## Getting Started

### 1. Connect to Your Database

1. Open DataAgent Desktop
2. Click **"New Connection"**
3. Enter your database credentials (PostgreSQL, MySQL, SQLite, or SQL Server)
4. Click **"Test Connection"** to verify

### 2. Configure Sampling (Optional)

By default, data sampling is **enabled** with sensible defaults. To customize:

1. In the connection settings, expand **"Data Sampling Settings"**
2. Adjust the controls:
   - **Enable Data Sampling**: Toggle on/off
   - **PII Filter Level**: Choose `strict`, `moderate`, or `off`
   - **Max Rows Per Table**: Default is 100 (range: 1–1000)
   - **Max Enum Values**: Default is 50 (range: 1–200)
   - **Sampling Timeout**: Default is 30 seconds per table (range: 1–300)

![Sampling Settings UI](frontend/src/components/connection/ConnectionSettings.tsx)

### 3. Ask Questions Naturally

Once connected, simply ask questions in plain English:

| Question | Before (guessed) | After (accurate) |
|----------|------------------|------------------|
| "Show published articles" | `status = 'active'` ❌ | `status = 'published'` ✅ |
| "Find admin users" | `role = 'administrator'` ❌ | `role = 'admin'` ✅ |
| "List premium subscriptions" | `type = 'pro'` ❌ | `type = 'premium'` ✅ |

### 4. How It Works Behind the Scenes

When you first connect (or rebuild topology):

1. The system scans your database schema
2. For each table, it runs **SELECT-only** queries to:
   - Count distinct values in columns with names like `status`, `type`, `role`, `category`
   - If ≤ 50 distinct values, collect them as "enum values"
   - Sample up to 100 representative rows
3. All data stays **on your machine** — nothing is sent to external services
4. Sampled data is stored **in memory only** and refreshed when topology rebuilds

## PII Filtering Levels

| Level | Behavior | Use Case |
|-------|----------|----------|
| **Strict** | Completely excludes columns matching PII patterns | Healthcare, finance, GDPR-sensitive data |
| **Moderate** (default) | Masks PII values (e.g., `****@example.com`) | General business analytics |
| **Off** | No filtering; all columns sampled | Internal/trusted environments only |

**Detected PII patterns**:
- Email addresses (`*email*`, `*mail*`)
- Phone numbers (`*phone*`, `*mobile*`, `*tel*`)
- Social Security Numbers (`*ssn*`, `*social*`)
- Credit cards (`*credit*`, `*card*`, `*cc*`)

## Performance

Sampling adds minimal overhead:

- **Small databases** (< 50 tables): < 2 seconds additional build time
- **Memory usage**: < 10 MB for 50 tables
- **Queries are safe**: All sampling uses `SELECT` only with `LIMIT`
- **Fails gracefully**: If a table is empty, locked, or times out, the system continues with schema-only metadata

## Troubleshooting

### "No sample data available"
- Check that **Enable Data Sampling** is turned on in connection settings
- Verify your database user has `SELECT` privileges on the tables
- Check the sampling timeout — large tables may need more time

### "Enum values are wrong"
- The system identifies enum columns by **low cardinality** (≤ 50 distinct values) + **naming patterns**
- If your enum column has > 50 values, increase **Max Enum Values** in settings
- If your column name doesn't match patterns (`status`, `type`, `role`, `category`, `state`), the system may miss it

### "PII not being masked"
- Ensure **PII Filter Level** is set to `moderate` or `strict`
- Check that your column names match known PII patterns (see table above)
- The system uses **column name patterns** + **content regex** — very custom column names may not be detected

### Performance concerns
- For very large databases (1000+ tables), sampling may take longer
- Reduce **Max Rows Per Table** to 10–20 for faster builds
- Reduce **Sampling Timeout** if you want faster failure on slow tables

## Security & Privacy

✅ **SELECT-only**: Sampling never modifies your database  
✅ **Local-only**: Sampled data never leaves your machine  
✅ **Ephemeral**: Data is stored in memory only, not on disk  
✅ **Audited**: All sampling operations are logged for compliance  

## Feedback

If you encounter issues or have suggestions for improving enum detection, please:
1. Check the [Feature Specification](spec.md) for detailed requirements
2. Review the [Data Model](data-model.md) for entity definitions
3. File an issue with your database dialect and schema details

---

**Next Steps**: Try asking a question that references a specific status, type, or role value in your database — you should see more accurate SQL generation immediately.
