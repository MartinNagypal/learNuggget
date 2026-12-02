<script>
    import katex from 'katex';
    import 'katex/dist/katex.min.css';
    let { text } = $props();

    // Splits the text into LaTeX parts ($$ … $$), text parts and line breaks.
    // A literal "\n" in the text becomes a line break. Inside $$ … $$ it is
    // left alone, because LaTeX commands like \neq or \nu start with \n too.
    const parts = $derived.by(() => {
        const result = [];
        const pieces = (text ?? '').split(/\$\$([\s\S]+?)\$\$/g);
        pieces.forEach((value, i) => {
            if (i % 2 === 1) {
                if (value.trim() !== '') result.push({ type: 'latex', value });
                return;
            }
            value.split('\\n').forEach((line, lineIndex) => {
                if (lineIndex > 0) result.push({ type: 'break' });
                if (line.trim() !== '') result.push({ type: 'text', value: line.trim() });
            });
        });
        return result;
    });
</script>

<div class="rich">
    {#each parts as part}
        {#if part.type === 'latex'}
            <div class="formula">
                {@html katex.renderToString(part.value, { displayMode: false, throwOnError: false })}
            </div>
        {:else if part.type === 'break'}
            <div class="lineBreak"></div>
        {:else}
            <div>{part.value}</div>
        {/if}
    {/each}
</div>

<style>
    .rich {
        display: flex;
        flex-direction: row;
        flex-wrap: wrap;
        align-items: center;
        gap: 5pt;
    }

    /* Takes a whole row with no height, so the next part starts on a new line */
    .lineBreak {
        flex-basis: 100%;
        height: 0;
    }

    .formula {
        color: var(--formula-color);
        font-weight: bold;
        margin-left: 5pt;
        margin-right: 5pt;
    }
</style>
