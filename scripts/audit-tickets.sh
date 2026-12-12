#!/bin/sh

# Audit ticket and board hygiene against the project's tracking rules.
#
# Usage: scripts/audit-tickets.sh
#
# Read-only. Requires an authenticated gh CLI with project scope. See
# DEVELOPMENT.md for when to run it. Exits 0 when clean, 1 on findings and 2 on
# a usage or permission problem.
#
# Environment:
#   HP_AUDIT_PROJECT_OWNER   project owner (default: repository owner)
#   HP_AUDIT_PROJECT_NUMBER  project number (default: 1)
#   HP_AUDIT_SINCE           pull request cutoff date (default: 2026-12-11)

set -eu

usage() {
	cat <<'EOF'
usage: scripts/audit-tickets.sh

Checks:
  - every issue is on the project board;
  - in-progress items have an assignee;
  - phase-labelled delivery tickets sit in their phase milestone;
  - each type/epic matches its milestone membership;
  - closed tickets have no unresolved unchecked items;
  - pull requests since the cutoff link an issue, unless Dependabot authored
    them with the HPDU prefix.
EOF
}

case "${1:-}" in
-h | --help)
	usage
	exit 0
	;;
"") ;;
*)
	usage >&2
	exit 2
	;;
esac

command -v gh >/dev/null 2>&1 || {
	echo "audit-tickets: gh is required" >&2
	exit 2
}
gh auth status >/dev/null 2>&1 || {
	echo "audit-tickets: gh must be authenticated" >&2
	exit 2
}

repo=$(gh repo view --json nameWithOwner -q .nameWithOwner)
project_owner=${HP_AUDIT_PROJECT_OWNER:-${repo%%/*}}
project_number=${HP_AUDIT_PROJECT_NUMBER:-1}
since=${HP_AUDIT_SINCE:-2026-12-11}

tmp=$(mktemp -d "${TMPDIR:-/tmp}/hp-audit.XXXXXX")
trap 'rm -rf "$tmp"' EXIT INT TERM
: >"$tmp/findings"

finding() {
	printf 'FAIL  %s\n' "$1"
	printf '%s\n' "$1" >>"$tmp/findings"
}

link() {
	printf 'https://github.com/%s/issues/%s' "$repo" "$1"
}

printf 'Ticket audit for %s\n' "$repo"
printf 'Project: %s/%s, pull requests since %s\n\n' "$project_owner" "$project_number" "$since"

# Issues and project membership.
gh api "repos/$repo/issues?state=all&per_page=100" --paginate \
	--jq '.[] | select(.pull_request == null) | .number' | sort >"$tmp/issues"

if ! gh project item-list "$project_number" --owner "$project_owner" \
	--format json --limit 200 \
	--jq '.items[] | select(.content.type == "Issue")
		| [.content.number, (.status // ""), ((.assignees // []) | join(","))]
		| @tsv' >"$tmp/items" 2>/dev/null; then
	echo "audit-tickets: cannot read the project; gh needs project scope" >&2
	exit 2
fi
cut -f1 "$tmp/items" | sort >"$tmp/board"

while IFS= read -r number; do
	[ -n "$number" ] && finding "#$number is not on the project board ($(link "$number"))"
done <<EOF
$(comm -23 "$tmp/issues" "$tmp/board")
EOF

while IFS="$(printf '\t')" read -r number item_status assignees; do
	[ -n "$number" ] || continue
	if [ "$item_status" = "In Progress" ] && [ -z "$assignees" ]; then
		finding "#$number is In Progress but has no assignee"
	fi
done <"$tmp/items"

# Phase-labelled delivery tickets must sit in their phase milestone.
gh api "repos/$repo/milestones?state=all&per_page=100" \
	--jq '.[] | "\(.number)\t\(.title)"' >"$tmp/milestones"

milestone_for_phase() {
	awk -F '\t' -v prefix="Phase $1 " 'index($2, prefix) == 1 { print $1; exit }' "$tmp/milestones"
}

gh api "repos/$repo/issues?state=all&per_page=100" --paginate \
	--jq '.[] | select(.pull_request == null)
		| select(any(.labels[]; .name | startswith("phase/")))
		| select(any(.labels[]; .name == "type/feature" or .name == "type/test"))
		| [.number, (.milestone.title // ""),
			([.labels[].name | select(startswith("phase/"))] | .[0])]
		| @tsv' >"$tmp/delivery"

delivery_count=$(wc -l <"$tmp/delivery" | tr -d ' ')

while IFS="$(printf '\t')" read -r number milestone phase; do
	[ -n "$number" ] || continue
	index=${phase#phase/}
	case "$milestone" in
	"Phase $index "*) : ;;
	*) finding "#$number ($phase) is not in its phase milestone (found '${milestone:-none}')" ;;
	esac
done <"$tmp/delivery"

# Each epic must match the membership of its milestone.
gh api "repos/$repo/issues?labels=type/epic&state=all&per_page=100" --paginate \
	--jq '.[] | select(.pull_request == null)
		| [.number, ([.labels[].name | select(startswith("phase/"))] | .[0] // "")]
		| @tsv' >"$tmp/epics"

epic_count=$(wc -l <"$tmp/epics" | tr -d ' ')

while IFS="$(printf '\t')" read -r epic phase; do
	[ -n "$epic" ] || continue
	if [ -z "$phase" ]; then
		finding "epic #$epic has no phase label ($(link "$epic"))"
		continue
	fi

	index=${phase#phase/}
	milestone=$(milestone_for_phase "$index")
	if [ -z "$milestone" ]; then
		finding "epic #$epic ($phase) has no matching milestone"
		continue
	fi

	gh api "repos/$repo/issues/$epic/sub_issues" --paginate \
		--jq '.[].number' | sort >"$tmp/children"
	gh api "repos/$repo/issues?milestone=$milestone&state=all&per_page=100" --paginate \
		--jq '.[] | select(.pull_request == null) | .number' | sort >"$tmp/milestone-issues"

	while IFS= read -r number; do
		[ -n "$number" ] && finding "#$number is in the $phase milestone but not under epic #$epic"
	done <<EOF
$(comm -13 "$tmp/children" "$tmp/milestone-issues")
EOF
	while IFS= read -r number; do
		[ -n "$number" ] && finding "#$number is under epic #$epic but not in the $phase milestone"
	done <<EOF
$(comm -23 "$tmp/children" "$tmp/milestone-issues")
EOF
done <"$tmp/epics"

# Closed tickets must not keep unresolved unchecked items.
gh api "repos/$repo/issues?state=all&per_page=100" --paginate \
	--jq '.[] | select(.pull_request == null)
		| select(.state == "closed")
		| select((.body // "") | split("\n")
			| map(select(test("^\\s*- \\[ \\]")) | select(contains("~~") | not))
			| length > 0)
		| select((.body // "") | contains("[!NOTE]") | not)
		| .number' >"$tmp/boxes"

while IFS= read -r number; do
	[ -n "$number" ] && finding "#$number is closed with an unresolved unchecked item"
done <"$tmp/boxes"

# Pull requests since the cutoff must link an issue. Dependabot-authored
# dependency updates may use the HPDU prefix instead; the prefix does not
# exempt human-authored pull requests.
gh pr list --state all --limit 200 --json number,state,title,body,createdAt,author \
	--jq '.[] | select(.createdAt >= "'"$since"'")
		| select(.state != "CLOSED")
		| select(((.title + " " + (.body // "")) | test("#[0-9]+|HP-[0-9]+")) | not)
		| select(
			(((.author.login // "") | test("^(app/)?dependabot(\\[bot\\])?$"))
				and (.title | startswith("HPDU: "))) | not)
		| "\(.number)\t\(.title)"' >"$tmp/prs"

while IFS="$(printf '\t')" read -r number title; do
	[ -n "$number" ] && finding "PR #$number does not link an issue: $title"
done <"$tmp/prs"

findings=$(wc -l <"$tmp/findings" | tr -d ' ')
issues=$(wc -l <"$tmp/issues" | tr -d ' ')

printf '\nChecked %s issues, %s delivery tickets and %s epics.\n' "$issues" "$delivery_count" "$epic_count"
if [ "$findings" -eq 0 ]; then
	printf 'PASS: no ticket or board drift found.\n'
	exit 0
fi
printf 'FAIL: %s finding(s).\n' "$findings"
exit 1
