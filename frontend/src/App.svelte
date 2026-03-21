<script>
    import { onMount } from 'svelte';
    import StatusBar from './components/StatusBar.svelte';
    import TokenInfo from './components/TokenInfo.svelte';
    import TunnelList from './components/TunnelList.svelte';
    import PinDialog from './components/PinDialog.svelte';
    import ImportDialog from './components/ImportDialog.svelte';
    import './style.css';

    let status = { tunnels: [], yubikey_connected: false, active_tunnel: null };
    let tokenInfo = null;
    let showPinDialog = false;
    let showImportDialog = false;
    let showSyncPinDialog = false;
    let connectingTunnel = '';
    let loading = false;
    let importLoading = false;
    let syncLoading = false;
    let error = '';
    let importError = '';
    let nextSlot = '';

    async function refreshStatus() {
        try {
            const s = await window.go.app.App.GetStatus();
            if (s) status = s;
        } catch (e) {
            console.error('Failed to get status:', e);
        }
    }

    onMount(() => {
        window.go.app.App.MarkWindowReady();
        refreshStatus();
        if (window.runtime && window.runtime.EventsOn) {
            window.runtime.EventsOn('status:update', (s) => {
                if (s) status = s;
            });
        }
        const interval = setInterval(refreshStatus, 10000);
        return () => clearInterval(interval);
    });

    // --- Connect ---
    function requestConnect(tunnelName) {
        connectingTunnel = tunnelName;
        showPinDialog = true;
        error = '';
    }

    async function handleConnect(event) {
        const { pin } = event.detail;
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
        showSyncPinDialog = false;
        connectingTunnel = '';
        error = '';
    }

    // --- Sync from token ---
    function requestSync() {
        showSyncPinDialog = true;
        error = '';
    }

    async function handleSync(event) {
        const { pin } = event.detail;
        syncLoading = true;
        error = '';
        try {
            const info = await window.go.app.App.LoadFromToken(pin);
            if (info) tokenInfo = info;
            showSyncPinDialog = false;
            await refreshStatus();
        } catch (e) {
            error = String(e);
        } finally {
            syncLoading = false;
        }
    }

    // --- Import ---
    function requestImport() {
        showImportDialog = true;
        importError = '';
        nextSlot = tokenInfo?.configs ? `5f${String(tokenInfo.configs.length + 1).padStart(4, '0')}` : '';
    }

    async function handleImport(event) {
        const { pin, name, config } = event.detail;
        importLoading = true;
        importError = '';
        try {
            await window.go.app.App.ImportConfig(pin, name, config);
            // Refresh token info
            const info = await window.go.app.App.GetTokenInfo(pin);
            if (info) tokenInfo = info;
            showImportDialog = false;
            await refreshStatus();
        } catch (e) {
            importError = String(e);
        } finally {
            importLoading = false;
        }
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

    <TokenInfo
        {tokenInfo}
        loading={syncLoading}
        on:sync={requestSync}
        on:import={requestImport}
    />

    {#if error && !showPinDialog && !showSyncPinDialog}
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

{#if showSyncPinDialog}
    <PinDialog
        tunnelName="token sync"
        loading={syncLoading}
        {error}
        on:submit={handleSync}
        on:cancel={handleCancelPin}
    />
{/if}

{#if showImportDialog}
    <ImportDialog
        loading={importLoading}
        error={importError}
        {nextSlot}
        on:import={handleImport}
        on:cancel={() => { showImportDialog = false; importError = ''; }}
    />
{/if}
