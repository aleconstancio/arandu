import "../../../chunks/index-server.js";
import { H as attr, U as escape_html, d as stringify, f as unsubscribe_stores, n as attr_class, nt as getContext, o as derived, s as ensure_array_like, u as store_get } from "../../../chunks/dev.js";
import "../../../chunks/client.js";
import { t as Omnibar } from "../../../chunks/src.js";
//#region ../../node_modules/.bun/@sveltejs+kit@2.60.1+f964e0a19a609031/node_modules/@sveltejs/kit/src/runtime/app/stores.js
/**
* A function that returns all of the contextual stores. On the server, this must be called during component initialization.
* Only use this if you need to defer store subscription until after the component has mounted, for some reason.
*
* @deprecated Use `$app/state` instead (requires Svelte 5, [see docs for more info](https://svelte.dev/docs/kit/migrating-to-sveltekit-2#SvelteKit-2.12:-$app-stores-deprecated))
*/
var getStores = () => {
	const stores$1 = getContext("__svelte__");
	return {
		/** @type {typeof page} */
		page: { subscribe: stores$1.page.subscribe },
		/** @type {typeof navigating} */
		navigating: { subscribe: stores$1.navigating.subscribe },
		/** @type {typeof updated} */
		updated: stores$1.updated
	};
};
/**
* A readable store whose value contains page data.
*
* On the server, this store can only be subscribed to during component initialization. In the browser, it can be subscribed to at any time.
*
* @deprecated Use `page` from `$app/state` instead (requires Svelte 5, [see docs for more info](https://svelte.dev/docs/kit/migrating-to-sveltekit-2#SvelteKit-2.12:-$app-stores-deprecated))
* @type {import('svelte/store').Readable<import('@sveltejs/kit').Page>}
*/
var page = { subscribe(fn) {
	return getStores().page.subscribe(fn);
} };
//#endregion
//#region src/routes/dashboard/+layout.svelte
function _layout($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		var $$store_subs;
		let { children } = $$props;
		let isOmnibarOpen = false;
		const navigationGroups = [{
			label: "Fluxo Operacional",
			items: [
				{
					title: "Ingestão",
					to: "/dashboard/ingestion",
					description: "Caixas de entrada e saúde de captura",
					icon: "📥"
				},
				{
					title: "Contexto",
					to: "/dashboard/context",
					description: "Dossiês e dependências locais",
					icon: "📁"
				},
				{
					title: "Triagem",
					to: "/dashboard/triage",
					description: "Correções e reenvio de prazos",
					icon: "🔍"
				},
				{
					title: "Auditoria",
					to: "/dashboard/audit",
					description: "Eventos e rastreabilidade",
					icon: "📜"
				}
			]
		}];
		const omnibarOptions = [
			{
				id: "triage",
				label: "Mesa de Triagem",
				description: "Verificar prazos pendentes",
				category: "Fluxo",
				action: () => window.location.href = "/dashboard/triage"
			},
			{
				id: "ingestion",
				label: "Monitor de Ingestão",
				description: "Visualizar logs de e-mail e sync",
				category: "Fluxo",
				action: () => window.location.href = "/dashboard/ingestion"
			},
			{
				id: "context",
				label: "Explorador de Contexto",
				description: "Gerenciar dossiês jurídicos",
				category: "Fluxo",
				action: () => window.location.href = "/dashboard/context"
			},
			{
				id: "audit",
				label: "Trilha de Auditoria",
				description: "Visualizar logs de execução",
				category: "Segurança",
				action: () => window.location.href = "/dashboard/audit"
			},
			{
				id: "logout",
				label: "Encerrar Sessão",
				description: "Log out da plataforma",
				category: "Sistema",
				action: () => window.location.href = "/"
			}
		];
		let currentTitle = derived(() => {
			const path = store_get($$store_subs ??= {}, "$page", page).url.pathname;
			if (path.includes("triage")) return "Mesa de Triagem";
			if (path.includes("ingestion")) return "Monitor de Ingestão";
			if (path.includes("context")) return "Dossiê de Contexto";
			if (path.includes("audit")) return "Trilha de Auditoria";
			return "Centro Operacional";
		});
		let currentDescription = derived(() => {
			const path = store_get($$store_subs ??= {}, "$page", page).url.pathname;
			if (path.includes("triage")) return "Resolução de conflitos de prazos e baixa confiança.";
			if (path.includes("ingestion")) return "Logs de captura de e-mails do TJSP em tempo real.";
			if (path.includes("context")) return "Mapeamento de dependências e estado de memória Cogitum.";
			if (path.includes("audit")) return "Rastreabilidade total das decisões do assistente.";
			return "Visão geral do fluxo controlado.";
		});
		let $$settled = true;
		let $$inner_renderer;
		function $$render_inner($$renderer) {
			$$renderer.push(`<div class="dashboard-shell svelte-2agd5u"><aside class="sidebar glass-panel svelte-2agd5u"><div class="brand svelte-2agd5u"><div class="logo svelte-2agd5u">⚖️</div> <div class="svelte-2agd5u"><span class="logo-sub mono svelte-2agd5u">TALOS</span> <h1 class="logo-main svelte-2agd5u">Controle</h1></div></div> <div class="scope-box svelte-2agd5u"><span class="scope-label mono svelte-2agd5u">ESCOPO V1</span> <h3 class="scope-title svelte-2agd5u">TJSP Cível de 1º Grau</h3> <p class="scope-text svelte-2agd5u">Revisão humana obrigatória ativa no agente.</p></div> <nav class="nav-menu svelte-2agd5u"><!--[-->`);
			const each_array = ensure_array_like(navigationGroups);
			for (let $$index_1 = 0, $$length = each_array.length; $$index_1 < $$length; $$index_1++) {
				let group = each_array[$$index_1];
				$$renderer.push(`<div class="nav-group svelte-2agd5u"><span class="group-label mono svelte-2agd5u">${escape_html(group.label)}</span> <div class="group-items svelte-2agd5u"><!--[-->`);
				const each_array_1 = ensure_array_like(group.items);
				for (let $$index = 0, $$length = each_array_1.length; $$index < $$length; $$index++) {
					let item = each_array_1[$$index];
					const isActive = store_get($$store_subs ??= {}, "$page", page).url.pathname === item.to;
					$$renderer.push(`<a${attr("href", item.to)}${attr_class(`nav-item glass-panel ${stringify(isActive ? "active" : "")}`, "svelte-2agd5u")}><div class="item-icon svelte-2agd5u">${escape_html(item.icon)}</div> <div class="item-details svelte-2agd5u"><span class="item-title svelte-2agd5u">${escape_html(item.title)}</span> <span class="item-desc svelte-2agd5u">${escape_html(item.description)}</span></div></a>`);
				}
				$$renderer.push(`<!--]--></div></div>`);
			}
			$$renderer.push(`<!--]--></nav> <div class="rule-box svelte-2agd5u"><span class="rule-label mono svelte-2agd5u">REGRA CRÍTICA</span> <h4 class="rule-title svelte-2agd5u">Prazo correto acima de estética</h4> <p class="rule-text svelte-2agd5u">O assistente destaca dados do tribunal, mas a validação final é de responsabilidade do advogado.</p></div></aside> <div class="main-content svelte-2agd5u"><header class="top-header glass-panel svelte-2agd5u"><div class="header-left svelte-2agd5u"><span class="header-pre mono svelte-2agd5u">PAINEL OPERACIONAL</span> <h2 class="header-title svelte-2agd5u">${escape_html(currentTitle())}</h2> <p class="header-desc svelte-2agd5u">${escape_html(currentDescription())}</p></div> <div class="header-right svelte-2agd5u"><button class="search-trigger glass-panel glass-interactive svelte-2agd5u"><span class="mono svelte-2agd5u">Press ⌘K or Ctrl+K to search</span> <kbd class="kbd-badge svelte-2agd5u">⌘K</kbd></button> <div class="status-chip glass-panel svelte-2agd5u"><div class="pulse-dot svelte-2agd5u"></div> <span class="status-text mono svelte-2agd5u">REALTIME CONNECTED</span></div></div></header> <main class="viewport svelte-2agd5u">`);
			children($$renderer);
			$$renderer.push(`<!----></main></div></div> `);
			Omnibar($$renderer, {
				options: omnibarOptions,
				get isOpen() {
					return isOmnibarOpen;
				},
				set isOpen($$value) {
					isOmnibarOpen = $$value;
					$$settled = false;
				}
			});
			$$renderer.push(`<!---->`);
		}
		do {
			$$settled = true;
			$$inner_renderer = $$renderer.copy();
			$$render_inner($$inner_renderer);
		} while (!$$settled);
		$$renderer.subsume($$inner_renderer);
		if ($$store_subs) unsubscribe_stores($$store_subs);
	});
}
//#endregion
export { _layout as default };
