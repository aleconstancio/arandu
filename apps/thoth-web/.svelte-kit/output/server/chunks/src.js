import "./index-server.js";
import { H as attr, U as escape_html, a as bind_props, d as stringify, i as attributes, n as attr_class, o as derived, s as ensure_array_like } from "./dev.js";
//#region ../../libs/polaris-ui/src/components/GlassCard.svelte
function GlassCard($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { children, class: className = "", interactive = false, onclick, $$slots, $$events, ...rest } = $$props;
		$$renderer.push(`<div${attributes({
			class: `glass-panel ${stringify(interactive ? "glass-interactive" : "")} ${stringify(className)}`,
			role: interactive ? "button" : void 0,
			tabindex: interactive ? 0 : void 0,
			...rest
		}, "svelte-8km4pz")}>`);
		children?.($$renderer);
		$$renderer.push(`<!----></div>`);
	});
}
//#endregion
//#region ../../libs/polaris-ui/src/components/Input.svelte
function Input($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { value = void 0, placeholder = "", type = "text", label = "", id = "", class: className = "", error = "", oninput, $$slots, $$events, ...rest } = $$props;
		$$renderer.push(`<div${attr_class(`input-container ${stringify(className)}`, "svelte-1ece2ph")}>`);
		if (label) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<label${attr("for", id)} class="input-label svelte-1ece2ph">${escape_html(label)}</label>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> <input${attributes({
			id,
			type,
			placeholder,
			value,
			class: `glass-input ${stringify(error ? "has-error" : "")}`,
			...rest
		}, "svelte-1ece2ph", void 0, void 0, 4)}/> `);
		if (error) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<span class="error-message svelte-1ece2ph">${escape_html(error)}</span>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--></div>`);
		bind_props($$props, { value });
	});
}
//#endregion
//#region ../../libs/polaris-ui/src/components/Omnibar.svelte
function Omnibar($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { placeholder = "Search commands, routes, memory...", options = [], isOpen = false, onClose } = $$props;
		let searchQuery = "";
		let selectedIndex = 0;
		let filteredOptions = derived(() => {
			return options;
		});
		if (isOpen) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="omnibar-backdrop svelte-ht9ix7" role="presentation"><div class="omnibar-container svelte-ht9ix7" role="presentation">`);
			GlassCard($$renderer, {
				class: "omnibar-card animate-pulse-glow",
				children: ($$renderer) => {
					$$renderer.push(`<div class="omnibar-header svelte-ht9ix7"><svg class="search-icon svelte-ht9ix7" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg> <input type="text"${attr("value", searchQuery)}${attr("placeholder", placeholder)} class="omnibar-input svelte-ht9ix7" autofocus=""/> <kbd class="shortcut-badge svelte-ht9ix7">ESC</kbd></div> `);
					if (filteredOptions().length > 0) {
						$$renderer.push("<!--[0-->");
						$$renderer.push(`<div class="options-list svelte-ht9ix7"><!--[-->`);
						const each_array = ensure_array_like(filteredOptions());
						for (let index = 0, $$length = each_array.length; index < $$length; index++) {
							let option = each_array[index];
							$$renderer.push(`<div${attr_class(`option-item ${stringify(index === selectedIndex ? "selected" : "")}`, "svelte-ht9ix7")} role="button"${attr("tabindex", 0)}><div class="option-details svelte-ht9ix7"><span class="option-label svelte-ht9ix7">${escape_html(option.label)}</span> `);
							if (option.description) {
								$$renderer.push("<!--[0-->");
								$$renderer.push(`<span class="option-description svelte-ht9ix7">${escape_html(option.description)}</span>`);
							} else $$renderer.push("<!--[-1-->");
							$$renderer.push(`<!--]--></div> `);
							if (option.category) {
								$$renderer.push("<!--[0-->");
								$$renderer.push(`<span class="option-category svelte-ht9ix7">${escape_html(option.category)}</span>`);
							} else $$renderer.push("<!--[-1-->");
							$$renderer.push(`<!--]--></div>`);
						}
						$$renderer.push(`<!--]--></div>`);
					} else {
						$$renderer.push("<!--[-1-->");
						$$renderer.push(`<div class="empty-state svelte-ht9ix7">No results found for "${escape_html(searchQuery)}"</div>`);
					}
					$$renderer.push(`<!--]-->`);
				},
				$$slots: { default: true }
			});
			$$renderer.push(`<!----></div></div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]-->`);
		bind_props($$props, { isOpen });
	});
}
//#endregion
export { Input as n, GlassCard as r, Omnibar as t };
