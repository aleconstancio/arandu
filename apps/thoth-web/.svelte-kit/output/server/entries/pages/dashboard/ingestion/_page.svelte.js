import { H as attr, U as escape_html, d as stringify, r as attr_style, s as ensure_array_like } from "../../../../chunks/dev.js";
import { r as GlassCard } from "../../../../chunks/src.js";
//#region src/routes/dashboard/ingestion/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let sources = [{
			id: "src-1",
			address: "operator@talos.network",
			provider: "Microsoft 365",
			status: "healthy",
			last_success: "2026-05-19T19:00:00Z",
			mode: "Sync Inbox",
			ownership: "Exclusive API"
		}, {
			id: "src-2",
			address: "tjsp-triage-mailbox@empresa.com.br",
			provider: "Google Workspace",
			status: "healthy",
			last_success: "2026-05-19T18:45:00Z",
			mode: "Sync Inbox",
			ownership: "Overlapped Ingest"
		}];
		let alerts = [{
			id: "alt-1",
			severity: "critical",
			title: "Token de Autenticação Expirando",
			description: "A API do Google Workspace para a caixa secundária expira em 2 dias. Ação necessária.",
			source: "src-2",
			created_at: "2026-05-19T15:20:00Z"
		}, {
			id: "alt-2",
			severity: "info",
			title: "Volume Elevado Detectado",
			description: "O TJSP Cível Central emitiu 45 novas intimações automáticas na última hora.",
			source: "Global Ingest",
			created_at: "2026-05-19T19:10:00Z"
		}];
		let isSyncing = false;
		$$renderer.push(`<div class="ingestion-dashboard svelte-1e8rrru">`);
		GlassCard($$renderer, {
			class: "sync-banner animate-pulse-glow",
			children: ($$renderer) => {
				$$renderer.push(`<div class="banner-left svelte-1e8rrru"><div class="pulsing-radar svelte-1e8rrru">📡</div> <div><h3 class="banner-title svelte-1e8rrru">Monitor de Ingestão de Atos</h3> <p class="banner-desc svelte-1e8rrru">Gerenciamento de conexões IMAP/API e logs de captura em tempo real do TJSP.</p></div></div> <button class="sync-btn glass-interactive svelte-1e8rrru"${attr("disabled", isSyncing, true)}>`);
				$$renderer.push("<!--[-1-->");
				$$renderer.push(`🔄 Sincronizar Canais Agora`);
				$$renderer.push(`<!--]--></button>`);
			},
			$$slots: { default: true }
		});
		$$renderer.push(`<!----> <div class="metrics-grid svelte-1e8rrru"><div class="metric-box glass-panel text-gradient-violet svelte-1e8rrru"><span class="metric-label mono svelte-1e8rrru">EVENTOS PROCESSADOS</span> <h2 class="metric-value svelte-1e8rrru">4.520</h2> <p class="metric-trend svelte-1e8rrru">📈 +12% esta semana</p></div> <div class="metric-box glass-panel text-gradient-gold svelte-1e8rrru"><span class="metric-label mono svelte-1e8rrru">PANDING TRIAGEM</span> <h2 class="metric-value svelte-1e8rrru">${escape_html(sources.length + 1)}</h2> <p class="metric-trend svelte-1e8rrru">🔍 Confirmação manual pendente</p></div> <div class="metric-box glass-panel svelte-1e8rrru"><span class="metric-label mono svelte-1e8rrru">FALHAS DE PARSE</span> <h2 class="metric-value svelte-1e8rrru" style="color: var(--state-danger)">0</h2> <p class="metric-trend svelte-1e8rrru">✅ 100% de integridade</p></div> <div class="metric-box glass-panel svelte-1e8rrru"><span class="metric-label mono svelte-1e8rrru">LATÊNCIA MÉDIA</span> <h2 class="metric-value svelte-1e8rrru" style="color: var(--accent-cyan)">8s</h2> <p class="metric-trend svelte-1e8rrru">⚡ Resposta ultrarrápida</p></div></div> <div class="details-split svelte-1e8rrru"><div class="sources-column glass-panel svelte-1e8rrru"><div class="section-header svelte-1e8rrru"><h3 class="mono text-gradient-violet svelte-1e8rrru">EMAIL SOURCES</h3> <button class="add-source-btn glass-panel glass-interactive svelte-1e8rrru">+ Adicionar Canal</button></div> <div class="sources-list svelte-1e8rrru"><!--[-->`);
		const each_array = ensure_array_like(sources);
		for (let $$index = 0, $$length = each_array.length; $$index < $$length; $$index++) {
			let source = each_array[$$index];
			$$renderer.push(`<div class="source-card glass-panel svelte-1e8rrru"><div class="source-info svelte-1e8rrru"><div class="mailbox-icon svelte-1e8rrru">📧</div> <div><h4 class="source-address svelte-1e8rrru">${escape_html(source.address)}</h4> <p class="source-meta mono svelte-1e8rrru">${escape_html(source.provider)} • ${escape_html(source.mode)} • ${escape_html(source.ownership)}</p></div></div> <div class="source-status-group svelte-1e8rrru"><div class="status-indicator svelte-1e8rrru"><span class="dot svelte-1e8rrru" style="background-color: var(--state-success)"></span> <span class="status-text mono svelte-1e8rrru">HEALTHY</span></div> <div class="sync-date-stat mono svelte-1e8rrru"><span>Last sync:</span> <span>${escape_html(new Date(source.last_success).toLocaleTimeString("pt-BR"))}</span></div></div></div>`);
		}
		$$renderer.push(`<!--]--></div></div> <div class="alerts-column flex-col svelte-1e8rrru"><div class="alerts-panel glass-panel svelte-1e8rrru"><div class="section-header svelte-1e8rrru"><h3 class="mono text-gradient-gold svelte-1e8rrru">OPERATIONAL ALERTS</h3></div> <div class="alerts-list svelte-1e8rrru"><!--[-->`);
		const each_array_1 = ensure_array_like(alerts);
		for (let $$index_1 = 0, $$length = each_array_1.length; $$index_1 < $$length; $$index_1++) {
			let alert = each_array_1[$$index_1];
			$$renderer.push(`<div class="alert-item glass-panel svelte-1e8rrru"${attr_style(`border-left: 3px solid ${stringify(alert.severity === "critical" ? "var(--state-danger)" : "var(--accent-cyan)")}`)}><div class="alert-top svelte-1e8rrru"><span class="alert-title font-bold svelte-1e8rrru">${escape_html(alert.title)}</span> <span class="alert-badge mono svelte-1e8rrru"${attr_style(`background: ${stringify(alert.severity === "critical" ? "rgba(239, 68, 68, 0.15)" : "rgba(34, 211, 238, 0.15)")}; color: ${stringify(alert.severity === "critical" ? "var(--state-danger)" : "var(--accent-cyan)")}`)}>${escape_html(alert.severity)}</span></div> <p class="alert-desc svelte-1e8rrru">${escape_html(alert.description)}</p> <div class="alert-meta mono svelte-1e8rrru"><span>${escape_html(alert.source)}</span> <span>${escape_html(new Date(alert.created_at).toLocaleTimeString("pt-BR"))}</span></div></div>`);
		}
		$$renderer.push(`<!--]--></div></div> <div class="ingest-gate-protocol glass-panel svelte-1e8rrru"><h4 class="mono svelte-1e8rrru">MECANISMO DE DE-DUPLICAÇÃO</h4> <p class="svelte-1e8rrru">Toda intimação ingerida passa por normalização de texto e FTS5. Se o hash do ato ordinatório ou o CNJ coincidir com eventos operacionais já processados na mesa de revisão, a entrada é descartada para evitar ações conflitantes.</p></div></div></div></div>`);
	});
}
//#endregion
export { _page as default };
