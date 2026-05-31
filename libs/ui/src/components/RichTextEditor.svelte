<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { EditorState } from 'prosemirror-state';
  import { EditorView } from 'prosemirror-view';
  import { schema, defaultMarkdownParser, defaultMarkdownSerializer } from 'prosemirror-markdown';
  import { keymap } from 'prosemirror-keymap';
  import { baseKeymap } from 'prosemirror-commands';
  import { history } from 'prosemirror-history';
  import { toggleMark, setBlockType, wrapIn, lift } from 'prosemirror-commands';
  import { undo, redo } from 'prosemirror-history';
  import Button from './Button.svelte';

  type ToolbarAction = 'bold' | 'italic' | 'code' | 'link' | 'heading' | 'list' | 'quote' | 'horizontalrule' | 'undo' | 'redo';

  let {
    value = $bindable(''),
    placeholder = 'Write something...',
    toolbar = ['bold', 'italic', 'code', 'heading', 'list', 'quote', 'horizontalrule', 'undo', 'redo'] as ToolbarAction[],
    class: className = '',
  }: {
    value?: string;
    placeholder?: string;
    toolbar?: ToolbarAction[];
    class?: string;
  } = $props();

  let editorEl = $state<HTMLDivElement>();
  let view: EditorView | undefined;

  function getToolbarCommand(tool: ToolbarAction) {
    switch (tool) {
      case 'bold': return () => toggleMark(schema.marks.strong)(view!.state, view!.dispatch);
      case 'italic': return () => toggleMark(schema.marks.em)(view!.state, view!.dispatch);
      case 'code': return () => toggleMark(schema.marks.code)(view!.state, view!.dispatch);
      case 'heading': return () => setBlockType(schema.nodes.heading, { level: 2 })(view!.state, view!.dispatch);
      case 'list': return () => wrapIn(schema.nodes.bullet_list)(view!.state, view!.dispatch);
      case 'quote': return () => wrapIn(schema.nodes.blockquote)(view!.state, view!.dispatch);
      case 'horizontalrule': return () => {
        const hr = schema.nodes.horizontal_rule.create();
        view!.dispatch(view!.state.tr.replaceSelectionWith(hr));
      };
      case 'undo': return () => undo(view!.state, view!.dispatch);
      case 'redo': return () => redo(view!.state, view!.dispatch);
      default: return () => {};
    }
  }

  onMount(() => {
    const doc = value ? defaultMarkdownParser.parse(value) : schema.node('doc', null, [schema.node('paragraph')]);
    const state = EditorState.create({
      doc: doc || schema.node('doc', null, [schema.node('paragraph')]),
      plugins: [
        history(),
        keymap(baseKeymap),
      ],
    });

    view = new EditorView(editorEl!, {
      state,
      dispatchTransaction(tr) {
        if (!view) return;
        const newState = view.state.apply(tr);
        view.updateState(newState);
        const serialized = defaultMarkdownSerializer.serialize(newState.doc);
        value = serialized ?? '';
      },
    });
  });

  onDestroy(() => view?.destroy());
</script>

<div class="rounded-[--radius] border overflow-hidden {className}" style="border-color: var(--border); background: var(--card);">
  {#if toolbar.length > 0}
    <div class="flex items-center gap-1 p-2" style="border-bottom: 1px solid var(--border);">
      {#each toolbar as tool}
        <Button variant="ghost" size="sm" onclick={getToolbarCommand(tool)}>
          {tool}
        </Button>
      {/each}
    </div>
  {/if}
  <div
    bind:this={editorEl}
    class="p-4 min-h-[200px] focus:outline-none"
    style="color: var(--foreground);"
  ></div>
</div>
