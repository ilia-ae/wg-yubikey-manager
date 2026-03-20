<script>
    import { createEventDispatcher, onMount } from 'svelte';

    export let tunnelName = '';
    export let loading = false;
    export let error = '';

    const dispatch = createEventDispatcher();
    let pin = '';
    let inputEl;

    onMount(() => {
        if (inputEl) inputEl.focus();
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
        <h2>YubiKey Authentication</h2>
        <p>Enter your YubiKey PIN to connect to <strong>{tunnelName}</strong>.<br/>
        <span style="font-size:11px; opacity:0.6;">After this, macOS will ask for your admin password.</span></p>

        {#if error}
            <div class="error-msg">{error}</div>
        {/if}

        <div class="input-wrapper">
            <span class="input-icon">&#x1f512;</span>
            <input
                bind:this={inputEl}
                bind:value={pin}
                type="password"
                placeholder="Enter PIN"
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
                    Authenticate & Connect
                {/if}
            </button>
        </div>
    </div>
</div>
