import { U as escape_html, d as stringify, r as attr_style, s as ensure_array_like } from "../../../../chunks/dev.js";
import { r as GlassCard } from "../../../../chunks/src.js";
//#region src/routes/dashboard/context/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let dossiers = [{
			id: "DOS-2026-0912",
			processo_id: "1029381-45.2026.8.26.0100",
			modo_sincronizacao: "Offline obsidian (Mente Mecânica)",
			origem: "TJSP Cível 1ª Instância",
			status_contexto: "sufficient",
			status_sync: "synced",
			recent_artifacts: [{
				nome: "Despacho Inicial - Contestação.pdf",
				categoria: "Decisão Judicial",
				status: "synced"
			}, {
				nome: "Procuracao_Assinada.pdf",
				categoria: "Representação",
				status: "synced"
			}],
			device: {
				nome: "NixOS Workstation (dedalo-node-1)",
				heartbeat: "2026-05-19T19:28:00Z",
				last_sync: "2026-05-19T19:29:12Z",
				health: "healthy"
			}
		}, {
			id: "DOS-2026-0915",
			processo_id: "2019482-12.2026.8.26.0000",
			modo_sincronizacao: "Cloud-Sync (Neon PG)",
			origem: "TJSP 2º Grau Cível",
			status_contexto: "insufficient",
			status_sync: "conflict",
			recent_artifacts: [{
				nome: "Acordao_Agravo_Recurso.pdf",
				categoria: "Acórdão",
				status: "conflict"
			}, {
				nome: "Peticiao_Contraminuta_Draft.md",
				categoria: "Petição Inicial",
				status: "pending"
			}],
			device: {
				nome: "Mobile Sync Daemon (orb-sync-dae)",
				heartbeat: "2026-05-19T19:15:00Z",
				last_sync: "2026-05-19T18:00:00Z",
				health: "degraded",
				failure: "OneDrive API Throttle: Re-trying in 15min"
			}
		}];
		$$renderer.push(`<div class="context-dashboard svelte-13l1ifz">`);
		GlassCard($$renderer, {
			class: "context-banner animate-pulse-glow",
			children: ($$renderer) => {
				$$renderer.push(`<div class="banner-left svelte-13l1ifz"><div class="pulsing-brain svelte-13l1ifz">🧠</div> <div class="svelte-13l1ifz"><h3 class="banner-title svelte-13l1ifz">Painel de Contexto Cogitum</h3> <p class="banner-desc svelte-13l1ifz">Suficiência de dossiês processuais, indexação FTS5 de PDFs e dependências do agente local.</p></div></div> <div class="status-shield glass-panel svelte-13l1ifz">🛡️ LOCAL-FIRST VERIFICATION ACTIVE</div>`);
			},
			$$slots: { default: true }
		});
		$$renderer.push(`<!----> <div class="metrics-grid svelte-13l1ifz"><div class="metric-box glass-panel text-gradient-violet svelte-13l1ifz"><span class="metric-label mono svelte-13l1ifz">DOSSIÊS SUFICIENTES</span> <h2 class="metric-value svelte-13l1ifz">12</h2> <p class="metric-trend svelte-13l1ifz">📂 Dossiês com contexto completo</p></div> <div class="metric-box glass-panel text-gradient-gold svelte-13l1ifz"><span class="metric-label mono svelte-13l1ifz">CONTEXTO INSUFICIENTE</span> <h2 class="metric-value svelte-13l1ifz">1</h2> <p class="metric-trend svelte-13l1ifz">⚠️ Falta petição ou procuração</p></div> <div class="metric-box glass-panel svelte-13l1ifz"><span class="metric-label mono svelte-13l1ifz">CONFLITOS DE ARQUIVO</span> <h2 class="metric-value svelte-13l1ifz" style="color: var(--state-danger)">1</h2> <p class="metric-trend svelte-13l1ifz">🚨 Conflito no OneDrive/Obsidian</p></div> <div class="metric-box glass-panel svelte-13l1ifz"><span class="metric-label mono svelte-13l1ifz">DISPOSITIVOS ATIVOS</span> <h2 class="metric-value svelte-13l1ifz" style="color: var(--accent-cyan)">2/2</h2> <p class="metric-trend svelte-13l1ifz">💻 Nós de processamento saudáveis</p></div></div> <div class="details-split svelte-13l1ifz"><div class="dossiers-column svelte-13l1ifz"><div class="section-header svelte-13l1ifz"><h3 class="mono text-gradient-violet svelte-13l1ifz">ACTIVE PROCESS DOSSIERS</h3></div> <div class="dossiers-list svelte-13l1ifz"><!--[-->`);
		const each_array = ensure_array_like(dossiers);
		for (let $$index_1 = 0, $$length = each_array.length; $$index_1 < $$length; $$index_1++) {
			let dossie = each_array[$$index_1];
			$$renderer.push(`<div class="dossier-card glass-panel svelte-13l1ifz"${attr_style(`border-top: 2px solid ${stringify(dossie.status_contexto === "sufficient" ? "var(--state-success)" : "var(--accent-gold)")}`)}><div class="dossier-header svelte-13l1ifz"><div class="svelte-13l1ifz"><span class="dossier-id mono svelte-13l1ifz">${escape_html(dossie.id)}</span> <h4 class="dossier-process font-bold svelte-13l1ifz">${escape_html(dossie.processo_id)}</h4> <p class="dossier-meta mono svelte-13l1ifz">Sync Mode: ${escape_html(dossie.modo_sincronizacao)} • Origin: ${escape_html(dossie.origem)}</p></div> <div class="pills-group svelte-13l1ifz"><span class="pill mono svelte-13l1ifz"${attr_style(`background: ${stringify(dossie.status_contexto === "sufficient" ? "rgba(16, 185, 129, 0.15)" : "rgba(245, 158, 11, 0.15)")}; color: ${stringify(dossie.status_contexto === "sufficient" ? "var(--state-success)" : "var(--accent-gold)")}`)}>${escape_html(dossie.status_contexto === "sufficient" ? "Sufficient" : "Insufficient Context")}</span> <span class="pill mono svelte-13l1ifz"${attr_style(`background: ${stringify(dossie.status_sync === "synced" ? "rgba(16, 185, 129, 0.15)" : "rgba(239, 68, 68, 0.15)")}; color: ${stringify(dossie.status_sync === "synced" ? "var(--state-success)" : "var(--state-danger)")}`)}>${escape_html(dossie.status_sync === "synced" ? "Synced" : "Conflict")}</span></div></div> <div class="dossier-details-grid svelte-13l1ifz"><div class="artifacts-box glass-panel svelte-13l1ifz"><div class="box-title mono svelte-13l1ifz">RECENT ARTEFACTS</div> <div class="artifacts-list svelte-13l1ifz"><!--[-->`);
			const each_array_1 = ensure_array_like(dossie.recent_artifacts);
			for (let $$index = 0, $$length = each_array_1.length; $$index < $$length; $$index++) {
				let art = each_array_1[$$index];
				$$renderer.push(`<div class="artifact-item glass-panel svelte-13l1ifz"><div class="svelte-13l1ifz"><span class="art-name svelte-13l1ifz">${escape_html(art.nome)}</span> <span class="art-cat mono svelte-13l1ifz">${escape_html(art.categoria)}</span></div> <span class="art-status mono svelte-13l1ifz"${attr_style(`color: ${stringify(art.status === "synced" ? "var(--state-success)" : art.status === "conflict" ? "var(--state-danger)" : "var(--accent-gold)")}`)}>${escape_html(art.status)}</span></div>`);
			}
			$$renderer.push(`<!--]--></div></div> <div class="device-box glass-panel svelte-13l1ifz"><div class="box-title mono svelte-13l1ifz">PRIMARY NODE CONFIG</div> <div class="device-details font-sans svelte-13l1ifz"><div class="detail-row svelte-13l1ifz"><span class="mono svelte-13l1ifz">NODE:</span> <span class="svelte-13l1ifz">${escape_html(dossie.device.nome)}</span></div> <div class="detail-row svelte-13l1ifz"><span class="mono svelte-13l1ifz">LAST SYNC:</span> <span class="svelte-13l1ifz">${escape_html(new Date(dossie.device.last_sync).toLocaleString("pt-BR"))}</span></div> <div class="detail-row svelte-13l1ifz"><span class="mono svelte-13l1ifz">HEARTBEAT:</span> <span class="svelte-13l1ifz">${escape_html(new Date(dossie.device.heartbeat).toLocaleTimeString("pt-BR"))}</span></div> `);
			if (dossie.device.failure) {
				$$renderer.push("<!--[0-->");
				$$renderer.push(`<div class="device-error-box font-bold mono svelte-13l1ifz">⚠️ ERROR: ${escape_html(dossie.device.failure)}</div>`);
			} else {
				$$renderer.push("<!--[-1-->");
				$$renderer.push(`<div class="device-success-box font-bold mono svelte-13l1ifz">✅ NODE OPERATING IN CRITICAL STRICT MODE</div>`);
			}
			$$renderer.push(`<!--]--></div></div></div></div>`);
		}
		$$renderer.push(`<!--]--></div></div> <div class="protocol-column flex-col svelte-13l1ifz"><div class="rules-panel glass-panel svelte-13l1ifz"><div class="section-header svelte-13l1ifz"><h3 class="mono text-gradient-gold svelte-13l1ifz">COGITUM LAWS</h3></div> <div class="laws-list text-sm leading-relaxed text-secondary svelte-13l1ifz"><div class="law-item glass-panel svelte-13l1ifz"><span class="law-num mono svelte-13l1ifz">LAW I</span> <p class="law-text svelte-13l1ifz">Nenhuma decisão ou prazo de tribunal cível pode ser gerado sem que a petição inicial e a intimação correspondente estejam indexadas com FTS5 no banco SQLite local.</p></div> <div class="law-item glass-panel svelte-13l1ifz"><span class="law-num mono svelte-13l1ifz">LAW II</span> <p class="law-text svelte-13l1ifz">Se houver conflito de sincronização local de arquivos, o motor Vico entrará em estado de quarentena cível (degrade), bloqueando atualizações automáticas na mesa de triagem até a resolução.</p></div></div></div> <div class="protocol-box glass-panel svelte-13l1ifz"><h4 class="mono svelte-13l1ifz">MEMÓRIA MENTE MECÂNICA</h4> <p class="svelte-13l1ifz">A sincronização com o cofre Obsidian Mente Mecânica é bidirecional. Mudanças na pasta \`/dossies\` do cofre re-mapeiam instantaneamente o grimoire relacional no banco SQLite local.</p></div></div></div></div>`);
	});
}
//#endregion
export { _page as default };
