import AddIcon from "@mui/icons-material/Add";
import DeleteIcon from "@mui/icons-material/Delete";
import EditIcon from "@mui/icons-material/Edit";
import Button from "@mui/material/Button";
import IconButton from "@mui/material/IconButton";
import Table from "@mui/material/Table";
import TableBody from "@mui/material/TableBody";
import TableCell from "@mui/material/TableCell";
import TableContainer from "@mui/material/TableContainer";
import TableHead from "@mui/material/TableHead";
import TableRow from "@mui/material/TableRow";
import Typography from "@mui/material/Typography";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import type { Area, Office } from "../../api/gen";
import { deleteOfficeMutation, listOfficesOptions, listOfficesQueryKey } from "../../api/gen/@tanstack/react-query.gen";
import { ErrorAlert } from "../../shared/ErrorAlert";
import { OfficeDialog } from "./OfficeDialog";

export function OfficesTable({ area, editable }: { area: Area; editable: boolean }) {
  const queryClient = useQueryClient();
  const offices = useQuery(listOfficesOptions({ path: { areaId: area.id } }));
  const [editing, setEditing] = useState<Office | "new" | null>(null);
  const remove = useMutation({
    ...deleteOfficeMutation(),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: listOfficesQueryKey({ path: { areaId: area.id } }) }),
  });

  const confirmDelete = (office: Office) => {
    if (window.confirm(`Amt „${office.name}“ wirklich löschen?`)) {
      remove.mutate({ path: { officeId: office.id } });
    }
  };

  return (
    <>
      <ErrorAlert error={offices.error ?? remove.error} />
      {offices.data?.length === 0 ? (
        <Typography color="text.secondary">Noch keine Ämter.</Typography>
      ) : (
        <TableContainer>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Amt</TableCell>
                <TableCell>Inhaber</TableCell>
                <TableCell>Vertretung</TableCell>
                {editable && <TableCell align="right" />}
              </TableRow>
            </TableHead>
            <TableBody>
              {offices.data?.map((office) => (
                <TableRow key={office.id}>
                  <TableCell>{office.name}</TableCell>
                  <TableCell>{office.holder?.displayName ?? "unbesetzt"}</TableCell>
                  <TableCell>{office.deputy?.displayName ?? "–"}</TableCell>
                  {editable && (
                    <TableCell align="right" sx={{ whiteSpace: "nowrap" }}>
                      <IconButton size="small" aria-label={`${office.name} bearbeiten`} onClick={() => setEditing(office)}>
                        <EditIcon fontSize="small" />
                      </IconButton>
                      <IconButton size="small" aria-label={`${office.name} löschen`} onClick={() => confirmDelete(office)}>
                        <DeleteIcon fontSize="small" />
                      </IconButton>
                    </TableCell>
                  )}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      )}
      {editable && (
        <Button size="small" startIcon={<AddIcon />} onClick={() => setEditing("new")} sx={{ mt: 1 }}>
          Amt hinzufügen
        </Button>
      )}
      {editing && <OfficeDialog areaId={area.id} office={editing === "new" ? undefined : editing} onClose={() => setEditing(null)} />}
    </>
  );
}
