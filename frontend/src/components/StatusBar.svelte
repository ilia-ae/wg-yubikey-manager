<script>
    export let yubiKeyConnected = false;
    export let activeTunnel = null;
</script>

<div class="status-bar">
    <div class="status-indicator">
        <span class="status-dot yubikey" class:absent={!yubiKeyConnected}></span>
        <span class="status-label">
            YubiKey {yubiKeyConnected ? 'ready' : 'not found'}
        </span>
    </div>

    <span class="status-spacer"></span>

    {#if activeTunnel}
        <div class="status-badge active">
            <span class="status-dot connected" style="width:6px;height:6px;"></span>
            {activeTunnel.name} &middot; {activeTunnel.interface}
        </div>
    {:else}
        <div class="status-badge inactive">
            No tunnel
        </div>
    {/if}
</div>
