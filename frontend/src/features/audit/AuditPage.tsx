import Button from "@mui/material/Button";
import Card from "@mui/material/Card";
import CircularProgress from "@mui/material/CircularProgress";
import Stack from "@mui/material/Stack";
import Table from "@mui/material/Table";
import TableBody from "@mui/material/TableBody";
import TableCell from "@mui/material/TableCell";
import TableContainer from "@mui/material/TableContainer";
import TableHead from "@mui/material/TableHead";
import TableRow from "@mui/material/TableRow";
import { useInfiniteQuery } from "@tanstack/react-query";

import { listAuditEntries } from "../../api/gen";
import { ErrorAlert } from "../../shared/ErrorAlert";
import { formatDateTime } from "../../shared/format";
import { PageHeader } from "../../shared/PageHeader";

const PAGE_SIZE = 50;

export function AuditPage() {
  const audit = useInfiniteQuery({
    queryKey: ["audit"],
    initialPageParam: undefined as number | undefined,
    queryFn: async ({ pageParam, signal }) => {
      const { data } = await listAuditEntries({ query: { limit: PAGE_SIZE, before: pageParam }, signal, throwOnError: true });
      return data;
    },
    getNextPageParam: (last) => last.nextBefore,
  });

  const entries = audit.data?.pages.flatMap((p) => p.entries) ?? [];

  return (
    <>
      <PageHeader title="Protokoll" description="Jede Änderung wird hier unveränderlich festgehalten." />
      <Stack spacing={2}>
        <ErrorAlert error={audit.error} />
        {audit.isPending && <CircularProgress />}
        {audit.data && (
          <Card variant="outlined">
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Zeitpunkt</TableCell>
                    <TableCell>Person</TableCell>
                    <TableCell>Was</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {entries.map((e) => (
                    <TableRow key={e.id}>
                      <TableCell sx={{ whiteSpace: "nowrap" }}>{formatDateTime(e.occurredAt)}</TableCell>
                      <TableCell>{e.actorName || "System"}</TableCell>
                      <TableCell>{e.summary}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          </Card>
        )}
        {audit.hasNextPage && (
          <Button onClick={() => void audit.fetchNextPage()} loading={audit.isFetchingNextPage} sx={{ alignSelf: "center" }}>
            Ältere Einträge laden
          </Button>
        )}
      </Stack>
    </>
  );
}
