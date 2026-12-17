import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import { CssBaseline, ThemeProvider, createTheme } from '@mui/material';
import '@fontsource-variable/archivo';
import { App } from './App';

const theme = createTheme({
  colorSchemes: {
    light: { palette: { primary: { main: '#1f2a44' }, secondary: { main: '#a87f2b', contrastText: '#fff' }, background: { default: '#f7f8fa' } } },
    dark: { palette: { primary: { main: '#a9b8dc' }, secondary: { main: '#c9a04e' }, background: { default: '#0e1018', paper: '#151926' } } },
  },
  typography: { fontFamily: '"Archivo Variable", system-ui, sans-serif', h4: { fontWeight: 800 }, h5: { fontWeight: 800 }, h6: { fontWeight: 700 }, button: { textTransform: 'none', fontWeight: 700 } },
  shape: { borderRadius: 6 },
});

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ThemeProvider theme={theme}>
      <CssBaseline enableColorScheme />
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </ThemeProvider>
  </StrictMode>,
);
