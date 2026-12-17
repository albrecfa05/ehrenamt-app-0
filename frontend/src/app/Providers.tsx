import CssBaseline from "@mui/material/CssBaseline";
import { ThemeProvider } from "@mui/material/styles";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { theme } from "./theme";

export function Providers({ children, queryClient }: { children: ReactNode; queryClient?: QueryClient }) {
  const [fallbackClient] = useState(() => new QueryClient());

  return (
    <QueryClientProvider client={queryClient ?? fallbackClient}>
      <ThemeProvider theme={theme}>
        <CssBaseline />
        {children}
      </ThemeProvider>
    </QueryClientProvider>
  );
}
