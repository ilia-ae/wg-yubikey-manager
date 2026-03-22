<script>
    import { createEventDispatcher } from 'svelte';
    import { Call } from '@wailsio/runtime';
    import TunnelCard from './TunnelCard.svelte';

    export let tunnels = [];
    export let loading = false;

    const dispatch = createEventDispatcher();
    const SVC = 'github.com/razqqm/wg-yubikey-manager/internal/app.App';

    let showAddForm = false;
    let newName = '';
    let newTag = '';

    async function addTunnel() {
        if (!newName.trim() || !newTag.trim()) return;
        try {
            await Call.ByName(`${SVC}.AddTunnel`, newName.trim(), newTag.trim());
            newName = '';
            newTag = '';
            showAddForm = false;
        } catch (e) {
            alert('Error: ' + e);
        }
    }

    async function removeTunnel(name) {
        try {
            await Call.ByName(`${SVC}.RemoveTunnel`, name);
        } catch (e) {
            console.error('Remove failed:', e);
        }
    }

    function handleKeydown(e) {
        if (e.key === 'Enter') addTunnel();
        if (e.key === 'Escape') { showAddForm = false; }
    }
</script>

<div class="section-header">
    <span class="section-title">Tunnels</span>
    <button class="btn btn-ghost btn-small" on:click={() => showAddForm = !showAddForm}>
        {showAddForm ? 'Cancel' : '+ Add'}
    </button>
</div>

{#if showAddForm}
    <!-- svelte-ignore a11y-no-static-element-interactions -->
    <div class="add-form" on:keydown={handleKeydown}>
        <div class="form-row">
            <div class="form-group" style="flex:1">
                <label class="form-label" for="tunnel-name">Name</label>
                <input id="tunnel-name" class="form-input" bind:value={newName} placeholder="e.g. home" />
            </div>
            <div class="form-group" style="flex:1">
                <label class="form-label" for="tunnel-tag">PIV Tag</label>
                <input id="tunnel-tag" class="form-input" bind:value={newTag} placeholder="e.g. 5f0001" />
            </div>
        </div>
        <div class="form-actions">
            <button class="btn btn-connect btn-small" on:click={addTunnel} disabled={!newName.trim() || !newTag.trim()}>
                Save Tunnel
            </button>
        </div>
    </div>
{/if}

<div class="tunnel-list">
    {#each tunnels as tunnel (tunnel.name)}
        <TunnelCard
            {tunnel}
            {loading}
            on:connect
            on:disconnect
            on:remove={() => removeTunnel(tunnel.name)}
        />
    {:else}
        <div class="empty-state">
            <div class="empty-state-icon">&#x1f510;</div>
            <div class="empty-state-text">
                No tunnels configured.<br/>
                Click <strong>+ Add</strong> to set up your first tunnel.
            </div>
        </div>
    {/each}
</div>
