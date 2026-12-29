// Written by `go test ./internal/adapter/in/cli -run Contract -update` in process/: what cos prints.
export const LIST = [
  {
    "number": 1,
    "pane": "w1:p2",
    "emoji": "🚀",
    "state": "waiting",
    "why": "comments",
    "since": 1797500000,
    "kind": "work",
    "repo": "api",
    "title": "<b> 로그인 & 세션",
    "note": "",
    "session": "abc",
    "opener": "",
    "step": 3,
    "uncommitted": 2,
    "prs": [
      {
        "url": "https://github.com/me/api/pull/1",
        "state": "OPEN",
        "ready": false,
        "draft": false,
        "ci": "failed",
        "conflict": false,
        "approved": [
          "alice"
        ],
        "enough": true,
        "needsApproval": true,
        "comments": {
          "alice": 1
        }
      },
      {
        "url": "https://github.com/me/web/pull/2",
        "state": "UNKNOWN",
        "ready": false,
        "draft": false,
        "ci": "",
        "conflict": null,
        "approved": [],
        "enough": false,
        "needsApproval": false,
        "comments": {}
      }
    ]
  },
  {
    "number": null,
    "pane": "w1:p3",
    "emoji": "",
    "state": "closed",
    "why": "",
    "since": 1797500000,
    "kind": "ask",
    "repo": "web",
    "title": "환율 문의",
    "note": "답변함",
    "session": "def",
    "opener": "w1:p2",
    "step": 0,
    "uncommitted": 0,
    "prs": []
  }
]

export const CHECK = {
  "news": [
    {
      "pane": "w1:p2",
      "session": "abc",
      "url": "https://github.com/me/api/pull/1",
      "text": "",
      "needs": [
        {
          "id": "c1",
          "kind": "comments"
        },
        {
          "id": "ci abc",
          "kind": "ci"
        }
      ]
    },
    {
      "pane": "w1:p20",
      "session": "mine",
      "url": "",
      "text": "Run `cos status`.",
      "needs": [
        {
          "id": "report mine",
          "kind": "report"
        }
      ]
    }
  ],
  "late": [
    {
      "pane": "w1:p3",
      "url": "https://github.com/me/web/pull/2"
    }
  ],
  "failure": "gh gave no answer in 20s"
}
