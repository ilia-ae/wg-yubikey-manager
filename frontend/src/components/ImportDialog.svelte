<script>
    import { createEventDispatcher, onMount } from 'svelte';

    export let loading = false;
    export let error = '';
    export let nextSlot = '';

    const dispatch = createEventDispatcher();
    let name = '';
    let configText = '';
    let tab = 'paste';
    let pin = '';
    let nameEl;
    let validationError = '';

    onMount(() => {
        if (nameEl) nameEl.focus();
    });

    function validate() {
        validationError = '';
        if (!name.trim()) { validationError = 'Name is required'; return false; }
        if (!/^[a-zA-Z0-9_-]+$/.test(name.trim())) { validationError = 'Name: only letters, numbers, - and _'; return false; }
        if (!configText.trim()) { validationError = 'Config is required'; return false; }
        if (!configText.includes('PrivateKey')) { validationError = 'Missing PrivateKey'; return false; }
        if (!configText.includes('Address')) { validationError = 'Missing Address'; return false; }
        if (!configText.includes('PublicKey')) { validationError = 'Missing PublicKey'; return false; }
        if (!configText.includes('Endpoint')) { validationError = 'Missing Endpoint'; return false; }
        if (!configText.includes('AllowedIPs')) { validationError = 'Missing AllowedIPs'; return false; }
        if (!pin.trim()) { validationError = 'PIN is required'; return false; }
        return true;
    }

    function submit() {
        if (!validate()) return;
        dispatch('import', { pin: pin.trim(), name: name.trim(), config: configText.trim() });
    }

    function handleFile(e) {
        const file = e.target.files?.[0];
        if (!file) return;
        const reader = new FileReader();
        reader.onload = (ev) => {
            configText = ev.target.result || '';
            if (!name.trim()) {
                name = file.name.replace(/\.conf$/, '');
            }
        };
        reader.onerror = () => {
            validationError = 'Failed to read file';
        };
        reader.readAsText(file);
    }

    function handleKeydown(e) {
        if (e.key === 'Escape') dispatch('cancel');
    }
</script>

<!-- svelte-ignore a11y-click-events-have-key-events -->
<!-- svelte-ignore a11y-no-static-element-interactions -->
<div class="modal-overlay" on:click|self={() => dispatch('cancel')}>
    <!-- svelte-ignore a11y-no-static-element-interactions -->
    <div class="modal" style="width: 440px;" on:keydown={handleKeydown}>
        <div class="modal-icon" style="background: rgba(251, 191, 36, 0.15);">&#x1F4E5;</div>
        <h2>Import Config to YubiKey</h2>
        <p>Encrypt and store a WireGuard config on your token.
            {#if nextSlot}
                <br/><span style="font-size: 11px; color: var(--accent);">Next free slot: <strong>{nextSlot}</strong></span>
            {/if}
        </p>

        {#if error || validationError}
            <div class="error-msg">{error || validationError}</div>
        {/if}

        <div class="form-group">
            <label class="form-label" for="import-name">Tunnel Name</label>
            <input id="import-name" class="form-input" bind:this={nameEl} bind:value={name} placeholder="e.g. office" disabled={loading} />
        </div>

        <div style="display: flex; gap: 6px; margin-bottom: 10px;">
            <button class="btn btn-small" class:btn-connect={tab === 'paste'} class:btn-ghost={tab !== 'paste'} on:click={() => tab = 'paste'}>
                Paste Config
            </button>
            <button class="btn btn-small" class:btn-connect={tab === 'file'} class:btn-ghost={tab !== 'file'} on:click={() => tab = 'file'}>
                Load .conf
            </button>
        </div>

        {#if tab === 'paste'}
            <div class="form-group">
                <textarea
                    class="form-input"
                    style="height: 140px; font-family: 'SF Mono', monospace; font-size: 11px; resize: vertical;"
                    bind:value={configText}
                    placeholder={"[Interface]\nPrivateKey = ...\nAddress = 10.0.0.2/24\nDNS = 1.1.1.1\n\n[Peer]\nPublicKey = ...\nEndpoint = vpn.example.com:51820\nAllowedIPs = 0.0.0.0/0"}
                    disabled={loading}
                ></textarea>
            </div>
        {:else}
            <div class="form-group">
                <input type="file" accept=".conf,.txt" on:change={handleFile}
                    style="font-size: 13px; color: var(--text-secondary);" disabled={loading} />
                {#if configText}
                    <div style="margin-top: 8px; font-size: 11px; color: var(--accent);">Config loaded ({configText.length} chars)</div>
                {/if}
            </div>
        {/if}

        <div class="form-group">
            <label class="form-label" for="import-pin">YubiKey PIN</label>
            <input id="import-pin" class="form-input" type="password" bind:value={pin}
                placeholder="YubiKey PIN" disabled={loading} autocomplete="off" />
        </div>

        <div class="modal-actions">
            <button class="btn btn-ghost" on:click={() => dispatch('cancel')} disabled={loading}>Cancel</button>
            <button class="btn btn-connect" on:click={submit} disabled={loading || !name.trim() || !configText.trim() || !pin.trim()}>
                {#if loading}
                    <span class="spinner"></span> Importing...
                {:else}
                    Import to {nextSlot || 'YubiKey'}
                {/if}
            </button>
        </div>
    </div>
</div>
