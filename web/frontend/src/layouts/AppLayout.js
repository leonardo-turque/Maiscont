import { Sidebar, Topbar, Badge, Button } from "../components/ui/index.js";

export function AppLayout({ tools, route, health }) {
  const current = route.path === "/conversions" ? "/conversoes" : route.path;
  const healthBadge =
    health === "ok"
      ? Badge("API online", "success")
      : health === "fail"
        ? Badge("API offline", "warning")
        : Badge("verificando", "info");

  return `
    <div class="app-shell">
      ${Sidebar({ tools, currentPath: current })}
      <main class="main">
        ${Topbar({
          eyebrow: route.eyebrow,
          title: route.title,
          subtitle: route.subtitle,
          actions: `<div class="status-row">${healthBadge}${Button({ id: "refreshRoute", label: "Atualizar", icon: "refresh", variant: "secondary" })}</div>`,
        })}
        <section class="content" id="app"></section>
      </main>
    </div>
    <div class="sidebar-scrim" id="sidebarScrim"></div>
  `;
}
