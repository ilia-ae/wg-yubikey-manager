<script>
    import { createEventDispatcher, onMount } from 'svelte';

    export let tunnelName = '';
    export let loading = false;
    export let error = '';

    const dispatch = createEventDispatcher();
    let pin = '';
    let pinEl;

    onMount(() => {
        if (pinEl) pinEl.focus();
    });

    function submit() {
        if (!pin.trim()) return;
        dispatch('submit', { pin: pin.trim() });
    }

    function handleKeydown(e) {
        if (e.key === 'Enter') submit();
        if (e.key === 'Escape') dispatch('cancel');
    }
</script>

<!-- svelte-ignore a11y-click-events-have-key-events -->
<!-- svelte-ignore a11y-no-static-element-interactions -->
<div class="modal-overlay" on:click|self={() => dispatch('cancel')}>
    <!-- svelte-ignore a11y-no-static-element-interactions -->
    <div class="modal" on:keydown={handleKeydown}>
        <div class="modal-icon">&#x1f511;</div>
        <h2>Connect to {tunnelName}</h2>
        <p>Enter your YubiKey PIN to establish the VPN tunnel.</p>

        {#if error}
            <div class="error-msg">{error}</div>
        {/if}

        <div class="input-wrapper">
            <span class="input-icon">&#x1f512;</span>
            <input
                bind:this={pinEl}
                bind:value={pin}
                type="password"
                placeholder="YubiKey PIN"
                disabled={loading}
                autocomplete="off"
            />
        </div>

        <div class="modal-actions">
            <button class="btn btn-ghost" on:click={() => dispatch('cancel')} disabled={loading}>
                Cancel
            </button>
            <button class="btn btn-connect" on:click={submit} disabled={loading || !pin.trim()}>
                {#if loading}
                    <span class="spinner"></span>
                    Connecting...
                {:else}
                    Connect
                {/if}
            </button>
        </div>
    </div>
</div>
