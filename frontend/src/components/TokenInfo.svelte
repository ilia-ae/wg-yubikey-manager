<script>
    import { createEventDispatcher } from 'svelte';

    export let tokenInfo = null;
    export let loading = false;

    const dispatch = createEventDispatcher();
</script>

{#if tokenInfo}
    <div class="status-bar" style="margin-bottom: 12px; font-size: 12px;">
        <span style="color: var(--text-secondary);">
            Token: <strong style="color: var(--text-primary);">{tokenInfo.used_slots}</strong> / {tokenInfo.total_slots} slots used
        </span>
        <span class="status-spacer"></span>
        <button class="btn btn-ghost btn-small" on:click={() => dispatch('sync')} disabled={loading}>
            {#if loading}<span class="spinner" style="width:12px;height:12px;"></span>{/if}
            Sync
        </button>
        <button class="btn btn-ghost btn-small" on:click={() => dispatch('import')} disabled={loading}>
            Import
        </button>
    </div>
{:else}
    <div class="status-bar" style="margin-bottom: 12px; font-size: 12px;">
        <span style="color: var(--text-muted);">Token info not loaded</span>
        <span class="status-spacer"></span>
        <button class="btn btn-ghost btn-small" on:click={() => dispatch('sync')} disabled={loading}>
            Load from token
        </button>
    </div>
{/if}
