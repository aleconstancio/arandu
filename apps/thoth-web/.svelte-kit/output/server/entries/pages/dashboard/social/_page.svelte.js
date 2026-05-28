import "../../../../chunks/index-server.js";
import { H as attr, U as escape_html, d as stringify, n as attr_class, o as derived, r as attr_style, s as ensure_array_like } from "../../../../chunks/dev.js";
import { n as Input } from "../../../../chunks/src.js";
//#region src/routes/dashboard/social/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let events = [];
		let selectedId = events[0]?.id;
		let activeEvent = derived(() => events.find((e) => e.id === selectedId) || events[0]);
		derived(() => events.findIndex((e) => e.id === selectedId));
		let processoIdInput = activeEvent()?.processo_sugerido || "";
		let $$settled = true;
		let $$inner_renderer;
		function $$render_inner($$renderer) {
			if (events.length === 0) {
				$$renderer.push("<!--[0-->");
				$$renderer.push(`<div class="empty-container svelte-1mq36zn"><div class="empty-graphic svelte-1mq36zn">📥</div> <h2 class="svelte-1mq36zn">Fila de Triagem Limpa</h2> <p class="svelte-1mq36zn">Todos os eventos de e-mail foram triados e promovidos com sucesso. Excelente trabalho!</p></div>`);
			} else {
				$$renderer.push("<!--[-1-->");
				$$renderer.push(`<div class="triage-grid svelte-1mq36zn"><div class="queue-sidebar glass-panel svelte-1mq36zn"><div class="sidebar-header svelte-1mq36zn"><span class="mono text-gradient-violet svelte-1mq36zn">PANDING QUEUE</span> <span class="badge mono svelte-1mq36zn">${escape_html(events.length)}</span></div> <div class="queue-list svelte-1mq36zn"><!--[-->`);
				const each_array = ensure_array_like(events);
				for (let $$index = 0, $$length = each_array.length; $$index < $$length; $$index++) {
					let event = each_array[$$index];
					const isActive = event.id === selectedId;
					$$renderer.push(`<button${attr_class(`queue-item glass-panel ${stringify(isActive ? "active" : "")}`, "svelte-1mq36zn")}><div class="item-meta svelte-1mq36zn"><span class="item-id mono svelte-1mq36zn">${escape_html(event.id)}</span> <span class="item-date mono svelte-1mq36zn">${escape_html(new Date(event.recebido_em).toLocaleTimeString("pt-BR", {
						hour: "2-digit",
						minute: "2-digit"
					}))}</span></div> <p class="item-subject svelte-1mq36zn">${escape_html(event.assunto)}</p> <div class="item-confidence svelte-1mq36zn"><span class="confidence-label mono svelte-1mq36zn">Confidence:</span> <span class="confidence-val mono svelte-1mq36zn"${attr_style(`color: ${stringify(event.confianca > 80 ? "var(--state-success)" : event.confianca > 50 ? "var(--state-warning)" : "var(--state-danger)")}`)}>${escape_html(event.confianca)}%</span></div></button>`);
				}
				$$renderer.push(`<!--]--></div> <div class="sidebar-footer mono svelte-1mq36zn">Press J/K to navigate queue</div></div> <div class="document-viewer glass-panel svelte-1mq36zn"><div class="doc-header svelte-1mq36zn"><span class="mono svelte-1mq36zn">RAW EMAIL CONTENTS</span> <span class="mono text-secondary svelte-1mq36zn">ID: ${escape_html(activeEvent()?.id)}</span></div> <div class="doc-paper svelte-1mq36zn"><div class="doc-watermark svelte-1mq36zn">⚖️</div> <div class="doc-top border-gradient svelte-1mq36zn"><h2 class="mono svelte-1mq36zn">PODER JUDICIÁRIO</h2> <span class="doc-subhead mono svelte-1mq36zn">Tribunal de Justiça do Estado de São Paulo</span></div> <div class="doc-meta svelte-1mq36zn"><div class="doc-meta-row svelte-1mq36zn"><span class="mono svelte-1mq36zn">DE:</span> <span class="svelte-1mq36zn">${escape_html(activeEvent()?.remetente)}</span></div> <div class="doc-meta-row svelte-1mq36zn"><span class="mono svelte-1mq36zn">DATA:</span> <span class="svelte-1mq36zn">${escape_html(new Date(activeEvent()?.recebido_em).toLocaleString("pt-BR"))}</span></div> <div class="doc-meta-row svelte-1mq36zn"><span class="mono svelte-1mq36zn">ASSUNTO:</span> <span class="svelte-1mq36zn">${escape_html(activeEvent()?.assunto)}</span></div></div> <div class="doc-body font-serif svelte-1mq36zn"><p class="svelte-1mq36zn">São Paulo, ${escape_html(new Date(activeEvent()?.recebido_em).toLocaleDateString("pt-BR", {
					day: "numeric",
					month: "long",
					year: "numeric"
				}))}.</p> <p class="font-bold svelte-1mq36zn">DESPACHO / ATO ORDINATÓRIO:</p> <div class="teor-block svelte-1mq36zn">"${escape_html(activeEvent()?.teor)}"</div> <p class="signature mono svelte-1mq36zn">Serventia Cível Central do TJSP</p></div></div></div> <div class="action-sidebar glass-panel svelte-1mq36zn"><div class="sidebar-header svelte-1mq36zn"><span class="mono text-gradient-gold svelte-1mq36zn">PROMOTION GATE</span></div> <div class="action-form svelte-1mq36zn"><div class="form-section svelte-1mq36zn"><span class="section-label mono svelte-1mq36zn">ASSOCIATE TARGET CNJ</span> `);
				Input($$renderer, {
					id: "processo-input",
					type: "text",
					placeholder: "0000000-00.2026.8.26.0000",
					label: "Número CNJ do Processo",
					get value() {
						return processoIdInput;
					},
					set value($$value) {
						processoIdInput = $$value;
						$$settled = false;
					}
				});
				$$renderer.push(`<!----></div> <div class="confidence-breakdown glass-panel svelte-1mq36zn"><span class="breakdown-label mono svelte-1mq36zn">AI EXTRACTION METRICS</span> <div class="gauge-container svelte-1mq36zn"><div class="gauge-track svelte-1mq36zn"><div class="gauge-bar svelte-1mq36zn"${attr_style(`width: ${stringify(activeEvent()?.confianca)}%; background-color: ${stringify(activeEvent()?.confianca > 80 ? "var(--accent-cyan)" : "var(--accent-gold)")}`)}></div></div> <span class="gauge-number mono svelte-1mq36zn">${escape_html(activeEvent()?.confianca)}%</span></div> <p class="breakdown-desc svelte-1mq36zn">${escape_html(activeEvent()?.confianca > 80 ? "Alta probabilidade de extração correta baseada no remetente e nos autos mencionados no e-mail." : "Extração inconclusiva. A verificação e o preenchimento manual do número do processo são obrigatórios.")}</p></div> <button class="promote-btn glass-interactive svelte-1mq36zn"${attr("disabled", !processoIdInput, true)}>Confirmar e Promover a Dossiê</button></div> <div class="triage-protocol-box glass-panel svelte-1mq36zn"><h4 class="mono svelte-1mq36zn">TALOS PROTOCOL</h4> <p class="svelte-1mq36zn">A promoção deste evento confirma a vinculação. O sistema criará imediatamente uma tarefa de extração cognitiva via Cogitum para computar os prazos fatais e os atos intimados.</p></div></div></div>`);
			}
			$$renderer.push(`<!--]-->`);
		}
		do {
			$$settled = true;
			$$inner_renderer = $$renderer.copy();
			$$render_inner($$inner_renderer);
		} while (!$$settled);
		$$renderer.subsume($$inner_renderer);
	});
}
//#endregion
export { _page as default };
