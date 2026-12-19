package macronx

import "testing"

func TestFormatCounts(t *testing.T) {
	tests := []struct {
		name   string
		counts InboxCounts
		want   string
	}{
		{
			name:   "all zero",
			counts: InboxCounts{Unprocessed: 0, Processed: 0, Archived: 0},
			want:   " [orange]Unprocessed:[white] [gray](0)[white]\n [green]Processed:[white]   [gray](0)[white]\n [cyan]Archived:[white]    [gray](0)[white]",
		},
		{
			name:   "all non-zero",
			counts: InboxCounts{Unprocessed: 3, Processed: 17, Archived: 10},
			want:   " [orange]Unprocessed:[white] [white](3)[white]\n [green]Processed:[white]   [white](17)[white]\n [cyan]Archived:[white]    [white](10)[white]",
		},
		{
			name:   "mixed zero and non-zero",
			counts: InboxCounts{Unprocessed: 0, Processed: 5, Archived: 0},
			want:   " [orange]Unprocessed:[white] [gray](0)[white]\n [green]Processed:[white]   [white](5)[white]\n [cyan]Archived:[white]    [gray](0)[white]",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatCounts(tc.counts)
			if got != tc.want {
				t.Errorf("formatCounts(%+v) =\n%q\nwant:\n%q", tc.counts, got, tc.want)
			}
		})
	}
}
