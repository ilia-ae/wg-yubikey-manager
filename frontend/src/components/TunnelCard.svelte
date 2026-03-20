<script>
    import { createEventDispatcher } from 'svelte';

    export let tunnel;
    export let loading = false;

    const dispatch = createEventDispatcher();

    $: isConnected = tunnel.status === 'connected';
</script>

<div class="tunnel-card" class:active={isConnected}>
    <div class="tunnel-header">
        <span class="tunnel-name">
            <span class="status-dot" class:connected={isConnected} class:disconnected={!isConnected}></span>
            {tunnel.name}
            <span class="tunnel-tag">{tunnel.tag}</span>
        </span>
        <span class="tunnel-status-badge" class:connected={isConnected} class:disconnected={!isConnected}>
            {isConnected ? 'Active' : 'Offline'}
        </span>
    </div>

    {#if isConnected}
        <div class="tunnel-details">
            {#if tunnel.interface}
                <div class="tunnel-detail">
                    <span class="tunnel-detail-label">Interface</span>
                    <span class="tunnel-detail-value">{tunnel.interface}</span>
                </div>
            {/if}
            {#if tunnel.endpoint}
                <div class="tunnel-detail">
                    <span class="tunnel-detail-label">Endpoint</span>
                    <span class="tunnel-detail-value">{tunnel.endpoint}</span>
                </div>
            {/if}
            {#if tunnel.connected_at}
                <div class="tunnel-detail">
                    <span class="tunnel-detail-label">Since</span>
                    <span class="tunnel-detail-value">{tunnel.connected_at}</span>
                </div>
            {/if}
        </div>
    {/if}

    <div class="tunnel-actions">
        {#if isConnected}
            <button
                class="btn btn-disconnect"
                disabled={loading}
                on:click={() => dispatch('disconnect')}
            >
                {#if loading}<span class="spinner"></span>{/if}
                Disconnect
            </button>
        {:else}
            <button
                class="btn btn-connect"
                disabled={loading}
                on:click={() => dispatch('connect', { name: tunnel.name })}
            >
                {#if loading}<span class="spinner"></span>{/if}
                Connect
            </button>
        {/if}
        {#if !isConnected}
            <button
                class="btn btn-ghost btn-icon btn-small"
                disabled={loading}
                on:click={() => dispatch('remove')}
                title="Remove tunnel"
            >
                &times;
            </button>
        {/if}
    </div>
</div>
