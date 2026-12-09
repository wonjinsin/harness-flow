# Behavior example

This fragment of `internal/core/domain/upload.go` moves a composed review rule into domain. It
extends existing `UploadReview{Upload,Drafts,Summary}`, `UploadSummary`, `Contact`,
`Group{ParentID}` and the unchanged pure rules `ValidateContact`, `CheckActiveGroup` and `NameKey`;
`ApplyAssessment` goes directly below `UploadReview`. `Contact` and `Duplicate` are values; `Group`
and `Draft` are entities, held by pointer as in `Drafts []*Draft` ([types.md](types.md)).

```go
type ContactRow struct {
    Contact           Contact
    GroupID           string
    UngroupedAccepted bool
    Group             *Group
    Parent            *Group
}

func (c ContactRow) NeedsGroup() bool {
    return c.GroupID == "" && !c.UngroupedAccepted
}

func (c ContactRow) Invalid(owner string) bool {
    if ValidateContact(c.Contact) != nil {
        return true
    }
    if c.GroupID == "" {
        return false
    }
    if c.Group == nil || c.Parent == nil {
        return true
    }
    return CheckActiveGroup(owner, c.Group, c.Parent) != nil || c.Parent.ParentID != ""
}

type ContactRows []*ContactRow

func (cs ContactRows) AccumulateSummary(owner string, summary UploadSummary) UploadSummary {
    for _, c := range cs {
        summary.Included++
        if c.NeedsGroup() {
            summary.NeedsGroup++
        }
        if c.Invalid(owner) {
            summary.Invalid++
        }
    }
    return summary
}

type Duplicate struct{ ID, Name string }
type Duplicates []*Duplicate

func (ds Duplicates) AppendMatchingIDs(ids []string, name string) []string {
    key := NameKey(name)
    for _, d := range ds {
        if NameKey(d.Name) == key {
            ids = append(ids, d.ID)
        }
    }
    return ids
}

func (r *UploadReview) ApplyAssessment(owner string, rows ContactRows, duplicates []Duplicates) {
    if r.Upload.Status == "uploading" {
        r.Upload.Status = "processing"
    }
    r.Summary = rows.AccumulateSummary(owner, r.Summary)
    for i, draft := range r.Drafts {
        draft.DuplicateIDs = duplicates[i].AppendMatchingIDs(draft.DuplicateIDs, draft.Name)
    }
}
```

The snapshot holds included rows for the whole upload, not the page, and one `Duplicates` list per
visible draft at its index; a missing or misaligned list is a port contract error, never truncated
or padded. Matching appends after prior IDs in order with repeats, never fuzzy or excluding.
`ApplyAssessment` changes a fresh response once and may reuse its slices; it copies no snapshot, and
uploading becomes processing only in the response. The service keeps its load, then reads:

```go
result := snapshot.Review
if err := domain.CheckUploadExpiry(result.Upload, now); err != nil {
    return result, err
}
result.ApplyAssessment(owner, snapshot.Included, snapshot.Duplicates)
return result, nil
```

These types move from `core/port/out` into domain; the snapshot container may stay in the port,
which imports domain, never the reverse ([types.md](types.md#ownership)). A read assessment never
authorizes a write: the write reloads its scoped state in the service's transaction and reapplies
these rules ([transactions.md](transactions.md)).

Beyond the owner checks in [behavior-ownership.md](behavior-ownership.md), cover ungrouped rows,
accepted or not, archived and foreign groups, missing references, deep parents, one `Invalid` for
several failures, off-page rows, canonical nonmatches and an empty `Duplicates`.

## Related files

- [testing.md](testing.md): where each check runs; [dependencies.md](dependencies.md): imports.
