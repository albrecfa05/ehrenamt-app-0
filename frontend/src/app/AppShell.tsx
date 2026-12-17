import AccountTreeIcon from "@mui/icons-material/AccountTree";
import HistoryIcon from "@mui/icons-material/History";
import HomeIcon from "@mui/icons-material/Home";
import MenuIcon from "@mui/icons-material/Menu";
import PeopleIcon from "@mui/icons-material/People";
import VolunteerActivismIcon from "@mui/icons-material/VolunteerActivism";
import AppBar from "@mui/material/AppBar";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Container from "@mui/material/Container";
import Drawer from "@mui/material/Drawer";
import IconButton from "@mui/material/IconButton";
import List from "@mui/material/List";
import ListItemButton from "@mui/material/ListItemButton";
import ListItemIcon from "@mui/material/ListItemIcon";
import ListItemText from "@mui/material/ListItemText";
import Menu from "@mui/material/Menu";
import MenuItem from "@mui/material/MenuItem";
import Toolbar from "@mui/material/Toolbar";
import Typography from "@mui/material/Typography";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link, Outlet, useNavigate, useRouterState } from "@tanstack/react-router";
import { useState, type ReactNode } from "react";

import { logoutMutation } from "../api/gen/@tanstack/react-query.gen";
import { useMe } from "../features/auth/session";
import { roleLabel } from "../shared/format";

const drawerWidth = 240;

type NavItem = { to: string; label: string; icon: ReactNode; adminOnly?: boolean };

const navItems: NavItem[] = [
  { to: "/", label: "Start", icon: <HomeIcon /> },
  { to: "/bereiche", label: "Bereiche & Ämter", icon: <AccountTreeIcon /> },
  { to: "/konten", label: "Konten", icon: <PeopleIcon />, adminOnly: true },
  { to: "/protokoll", label: "Protokoll", icon: <HistoryIcon />, adminOnly: true },
];

export function AppShell() {
  const me = useMe();
  const [mobileOpen, setMobileOpen] = useState(false);
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const items = navItems.filter((i) => !i.adminOnly || me.user.role === "admin");
  const hideNav = me.user.mustChangePassword;

  const nav = (
    <List>
      {items.map((item) => (
        <ListItemButton
          key={item.to}
          component={Link}
          to={item.to}
          selected={pathname === item.to}
          onClick={() => setMobileOpen(false)}
        >
          <ListItemIcon>{item.icon}</ListItemIcon>
          <ListItemText primary={item.label} />
        </ListItemButton>
      ))}
    </List>
  );

  return (
    <Box sx={{ display: "flex", minHeight: "100vh" }}>
      <AppBar position="fixed" sx={{ zIndex: (t) => t.zIndex.drawer + 1 }}>
        <Toolbar>
          {!hideNav && (
            <IconButton color="inherit" edge="start" aria-label="Menü öffnen" onClick={() => setMobileOpen(true)} sx={{ mr: 1, display: { md: "none" } }}>
              <MenuIcon />
            </IconButton>
          )}
          <VolunteerActivismIcon sx={{ mr: 1.5 }} />
          <Typography variant="h6" component="div" sx={{ flexGrow: 1 }}>
            Ehrenamt
          </Typography>
          <UserMenu />
        </Toolbar>
      </AppBar>

      {!hideNav && (
        <>
          <Drawer
            variant="temporary"
            open={mobileOpen}
            onClose={() => setMobileOpen(false)}
            sx={{ display: { xs: "block", md: "none" }, "& .MuiDrawer-paper": { width: drawerWidth } }}
          >
            <Toolbar />
            {nav}
          </Drawer>
          <Drawer
            variant="permanent"
            sx={{ display: { xs: "none", md: "block" }, width: drawerWidth, flexShrink: 0, "& .MuiDrawer-paper": { width: drawerWidth } }}
          >
            <Toolbar />
            {nav}
          </Drawer>
        </>
      )}

      <Box component="main" sx={{ flexGrow: 1, minWidth: 0 }}>
        <Toolbar />
        <Container maxWidth="lg" sx={{ py: 4 }}>
          <Outlet />
        </Container>
      </Box>
    </Box>
  );
}

function UserMenu() {
  const me = useMe();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const logout = useMutation({
    ...logoutMutation(),
    onSettled: async () => {
      queryClient.clear();
      await navigate({ to: "/anmelden" });
    },
  });

  return (
    <>
      <Button color="inherit" onClick={(e) => setAnchor(e.currentTarget)} sx={{ textTransform: "none" }}>
        {me.user.displayName}
      </Button>
      <Menu anchorEl={anchor} open={anchor !== null} onClose={() => setAnchor(null)}>
        <MenuItem disabled>
          {me.user.username} · {roleLabel[me.user.role]}
        </MenuItem>
        <MenuItem component={Link} to="/passwort" onClick={() => setAnchor(null)}>
          Passwort ändern
        </MenuItem>
        <MenuItem onClick={() => logout.mutate({})}>Abmelden</MenuItem>
      </Menu>
    </>
  );
}
