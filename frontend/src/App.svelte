<script>
    import { onMount } from 'svelte';
    import StatusBar from './components/StatusBar.svelte';
    import TunnelList from './components/TunnelList.svelte';
    import PinDialog from './components/PinDialog.svelte';
    import './style.css';

    let status = { tunnels: [], yubikey_connected: false, active_tunnel: null };
    let showPinDialog = false;
    let connectingTunnel = '';
    let loading = false;
    let error = '';

    async function refreshStatus() {
        try {
            const s = await window.go.app.App.GetStatus();
            if (s) status = s;
        } catch (e) {
            console.error('Failed to get status:', e);
        }
    }

    onMount(() => {
        refreshStatus();

        // Listen for status updates from Go backend
        if (window.runtime && window.runtime.EventsOn) {
            window.runtime.EventsOn('status:update', (s) => {
                if (s) status = s;
            });
        }

        // Poll status every 5 seconds as fallback
        const interval = setInterval(refreshStatus, 5000);
        return () => clearInterval(interval);
    });

    function requestConnect(tunnelName) {
        connectingTunnel = tunnelName;
        showPinDialog = true;
        error = '';
    }

    async function handleConnect(event) {
        const pin = event.detail.pin;
        loading = true;
        error = '';

        try {
            await window.go.app.App.Connect(connectingTunnel, pin);
            showPinDialog = false;
            connectingTunnel = '';
            await refreshStatus();
        } catch (e) {
            error = String(e);
        } finally {
            loading = false;
        }
    }

    async function handleDisconnect() {
        loading = true;
        error = '';
        try {
            await window.go.app.App.Disconnect();
            await refreshStatus();
        } catch (e) {
            error = String(e);
        } finally {
            loading = false;
        }
    }

    function handleCancelPin() {
        showPinDialog = false;
        connectingTunnel = '';
        error = '';
    }
</script>

<div class="titlebar">
    <h1>WG YubiKey Manager</h1>
</div>

<div class="content">
    <StatusBar
        yubiKeyConnected={status.yubikey_connected}
        activeTunnel={status.active_tunnel}
    />

    {#if error && !showPinDialog}
        <div class="error-msg">{error}</div>
    {/if}

    <TunnelList
        tunnels={status.tunnels || []}
        {loading}
        on:connect={(e) => requestConnect(e.detail.name)}
        on:disconnect={handleDisconnect}
    />
</div>

{#if showPinDialog}
    <PinDialog
        tunnelName={connectingTunnel}
        {loading}
        {error}
        on:submit={handleConnect}
        on:cancel={handleCancelPin}
    />
{/if}
