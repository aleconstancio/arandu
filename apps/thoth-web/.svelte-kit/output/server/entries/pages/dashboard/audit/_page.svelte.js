import { U as escape_html, d as stringify, r as attr_style, s as ensure_array_like } from "../../../../chunks/dev.js";
import { r as GlassCard } from "../../../../chunks/src.js";
//#region src/routes/dashboard/audit/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let logs = [
			{
				id: "TX-2026-0041",
				processo: "1029381-45.2026.8.26.0100",
				action: "Prazo Computado",
				detail: "Prazo de 15 dias úteis de Réplica à Contestação mapeado para 16/06/2026.",
				operator: "ale (A.L.E)",
				timestamp: "2026-05-19T19:29:12Z",
				integrity: "0x8f2c...e90b",
				status: "confirmed"
			},
			{
				id: "TX-2026-0038",
				processo: "2019482-12.2026.8.26.0000",
				action: "Dossiê Ingerido",
				detail: "Evento EVT-2026-9812 associado manualmente ao processo.",
				operator: "ale (A.L.E)",
				timestamp: "2026-05-19T18:12:00Z",
				integrity: "0x1a7e...4c8f",
				status: "confirmed"
			},
			{
				id: "TX-2026-0032",
				processo: "1029381-45.2026.8.26.0100",
				action: "Monólogo Interno Cogitum",
				detail: "Processamento cognitivo do Despacho de fls. 142. Identificado ato intimatório.",
				operator: "SYSTEM (Autonomous stage)",
				timestamp: "2026-05-19T15:40:00Z",
				integrity: "0xf4d3...22ee",
				status: "verified"
			}
		];
		$$renderer.push(`<div class="audit-dashboard svelte-17q3afv">`);
		GlassCard($$renderer, {
			class: "audit-banner animate-pulse-glow",
			children: ($$renderer) => {
				$$renderer.push(`<div class="banner-left svelte-17q3afv"><div class="pulsing-ledger svelte-17q3afv">📜</div> <div><h3 class="banner-title svelte-17q3afv">Livro de Auditoria Imutável</h3> <p class="banner-desc svelte-17q3afv">Rastreabilidade ponta a ponta. Cada análise, monólogo e decisão do motor Vico é registrada com sua assinatura.</p></div></div> <div class="integrity-badge glass-panel svelte-17q3afv">🔐 SYSTEM HASH: 9F8A2B...E71D00</div>`);
			},
			$$slots: { default: true }
		});
		$$renderer.push(`<!----> <div class="details-split svelte-17q3afv"><div class="ledger-column glass-panel svelte-17q3afv"><div class="section-header svelte-17q3afv"><h3 class="mono text-gradient-violet svelte-17q3afv">IMMUTABLE OPERATIONS LEDGER</h3></div> <div class="logs-list svelte-17q3afv"><!--[-->`);
		const each_array = ensure_array_like(logs);
		for (let $$index = 0, $$length = each_array.length; $$index < $$length; $$index++) {
			let log = each_array[$$index];
			$$renderer.push(`<div class="log-card glass-panel svelte-17q3afv"><div class="log-top svelte-17q3afv"><div class="log-left svelte-17q3afv"><span class="log-id mono svelte-17q3afv">${escape_html(log.id)}</span> <span class="log-action font-bold svelte-17q3afv">${escape_html(log.action)}</span> <span class="log-process mono svelte-17q3afv">${escape_html(log.processo)}</span></div> <span class="log-status-pill mono svelte-17q3afv"${attr_style(`background: ${stringify(log.status === "confirmed" ? "rgba(16, 185, 129, 0.12)" : "rgba(138, 43, 226, 0.12)")}; color: ${stringify(log.status === "confirmed" ? "var(--state-success)" : "var(--accent-violet)")}`)}>${escape_html(log.status)}</span></div> <p class="log-detail svelte-17q3afv">${escape_html(log.detail)}</p> <div class="log-footer mono svelte-17q3afv"><div class="footer-left svelte-17q3afv"><span>OPERATOR: ${escape_html(log.operator)}</span> <span>•</span> <span>${escape_html(new Date(log.timestamp).toLocaleString("pt-BR"))}</span></div> <div class="hash-signature svelte-17q3afv">🔑 HASH: ${escape_html(log.integrity)}</div></div></div>`);
		}
		$$renderer.push(`<!--]--></div></div> <div class="strict-rules-column flex-col svelte-17q3afv"><div class="protocol-panel glass-panel svelte-17q3afv"><div class="section-header svelte-17q3afv"><h3 class="mono text-gradient-gold svelte-17q3afv">LEDGER SECURITY LAWS</h3></div> <div class="rules-list text-sm leading-relaxed text-secondary svelte-17q3afv"><div class="rule-item glass-panel svelte-17q3afv"><span class="rule-title font-bold text-gradient-gold svelte-17q3afv">Sem Caminho de Sucesso Silencioso</span> <p class="rule-desc mt-2 svelte-17q3afv">Nenhuma mudança de estado processual (triagem, promoção ou expiração de prazos) é executada pelo backend em silêncio. Qualquer anomalia, conflito ou alteração gera um registro de auditoria criptografado.</p></div> <div class="rule-item glass-panel svelte-17q3afv"><span class="rule-title font-bold text-gradient-violet svelte-17q3afv">Assinatura Digital</span> <p class="rule-desc mt-2 svelte-17q3afv">Ações executadas por operadores humanos requerem login ativo e chave de dispositivo. Decisões do bot exigem validação prévia de assembly da memória Cogitum.</p></div></div></div> <div class="ledger-lockbox glass-panel svelte-17q3afv"><h4 class="mono svelte-17q3afv">VERIFICADOR DE INTEGRIDADE</h4> <p class="svelte-17q3afv">A trilha de auditoria utiliza hashing encadeado (SHA-256). Qualquer modificação maliciosa nas tabelas de banco locais invalida instantaneamente a assinatura de encadeamento, forçando o motor a suspender as operações do bot.</p></div></div></div></div>`);
	});
}
//#endregion
export { _page as default };
