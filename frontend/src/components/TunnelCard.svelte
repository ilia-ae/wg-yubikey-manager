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
            <div class="tunnel-detail">
                <span class="tunnel-detail-label">Interface</span>
                <span class="tunnel-detail-value">{tunnel.interface}</span>
            </div>
            {#if tunnel.local_ip}
                <div class="tunnel-detail">
                    <span class="tunnel-detail-label">Local IP</span>
                    <span class="tunnel-detail-value">{tunnel.local_ip}</span>
                </div>
            {/if}
            <div class="tunnel-detail">
                <span class="tunnel-detail-label">Endpoint</span>
                <span class="tunnel-detail-value">{tunnel.endpoint}</span>
            </div>
            {#if tunnel.listen_port}
                <div class="tunnel-detail">
                    <span class="tunnel-detail-label">Listen Port</span>
                    <span class="tunnel-detail-value">{tunnel.listen_port}</span>
                </div>
            {/if}
            {#if tunnel.allowed_ips}
                <div class="tunnel-detail">
                    <span class="tunnel-detail-label">Allowed IPs</span>
                    <span class="tunnel-detail-value">{tunnel.allowed_ips}</span>
                </div>
            {/if}
            {#if tunnel.connected_at}
                <div class="tunnel-detail">
                    <span class="tunnel-detail-label">Connected</span>
                    <span class="tunnel-detail-value">{tunnel.connected_at}</span>
                </div>
            {/if}
            {#if tunnel.uptime}
                <div class="tunnel-detail">
                    <span class="tunnel-detail-label">Uptime</span>
                    <span class="tunnel-detail-value">{tunnel.uptime}</span>
                </div>
            {/if}
        </div>

        {#if tunnel.ping_ms || tunnel.last_handshake || tunnel.transfer_rx}
            <div class="tunnel-details" style="margin-top: 6px;">
                {#if tunnel.ping_ms}
                    <div class="tunnel-detail">
                        <span class="tunnel-detail-label">Ping {tunnel.ping_target || ''}</span>
                        <span class="tunnel-detail-value" class:ping-ok={tunnel.ping_ms !== 'timeout'} class:ping-fail={tunnel.ping_ms === 'timeout'}>
                            {tunnel.ping_ms}
                        </span>
                    </div>
                {/if}
                {#if tunnel.last_handshake}
                    <div class="tunnel-detail">
                        <span class="tunnel-detail-label">Handshake</span>
                        <span class="tunnel-detail-value">{tunnel.last_handshake}</span>
                    </div>
                {/if}
                {#if tunnel.transfer_rx || tunnel.transfer_tx}
                    <div class="tunnel-detail">
                        <span class="tunnel-detail-label">Transfer</span>
                        <span class="tunnel-detail-value">&#x2B07; {tunnel.transfer_rx || '0'}  &#x2B06; {tunnel.transfer_tx || '0'}</span>
                    </div>
                {/if}
            </div>
        {/if}

        {#if tunnel.public_key}
            <div class="tunnel-details" style="margin-top: 6px;">
                <div class="tunnel-detail" style="flex-basis: 100%;">
                    <span class="tunnel-detail-label">Public Key</span>
                    <span class="tunnel-detail-value" style="font-size: 10px; word-break: break-all;">{tunnel.public_key}</span>
                </div>
                {#if tunnel.peer_key}
                    <div class="tunnel-detail" style="flex-basis: 100%;">
                        <span class="tunnel-detail-label">Peer Key</span>
                        <span class="tunnel-detail-value" style="font-size: 10px; word-break: break-all;">{tunnel.peer_key}</span>
                    </div>
                {/if}
            </div>
        {/if}
    {/if}

    <div class="tunnel-actions" style="display: flex; gap: 8px;">
        {#if isConnected}
            <button class="btn btn-disconnect" style="flex: 1;" disabled={loading} on:click={() => dispatch('disconnect')}>
                {#if loading}<span class="spinner"></span>{/if}
                Disconnect
            </button>
        {:else}
            <button class="btn btn-connect" style="flex: 1;" disabled={loading} on:click={() => dispatch('connect', { name: tunnel.name })}>
                {#if loading}<span class="spinner"></span>{/if}
                Connect
            </button>
            <button class="btn btn-ghost btn-icon btn-small" disabled={loading} on:click={() => dispatch('remove')} title="Remove">
                &times;
            </button>
        {/if}
    </div>
</div>

<style>
    .ping-ok { color: var(--accent); }
    .ping-fail { color: var(--danger); }
</style>
