<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    value?: string;
    placeholder?: string;
    type?: string;
    disabled?: boolean;
    class?: string;
    icon?: Snippet;
    trailingIcon?: Snippet;
    oninput?: (e: Event) => void;
    onchange?: (e: Event) => void;
    onkeydown?: (e: KeyboardEvent) => void;
  }

  let {
    value = $bindable(''),
    placeholder = '',
    type = 'text',
    disabled = false,
    class: className = '',
    icon,
    trailingIcon,
    oninput,
    onchange,
    onkeydown,
    ...rest
  }: Props = $props();
</script>

<div class="marlakit-input-wrap {className}" class:disabled>
  {#if icon}
    <div class="input-icon leading-icon">
      {@render icon()}
    </div>
  {/if}

  <input
    {type}
    {placeholder}
    {disabled}
    bind:value
    {oninput}
    {onchange}
    {onkeydown}
    spellcheck="false"
    class="marlakit-input-field"
    {...rest}
  />

  {#if trailingIcon}
    <div class="input-icon trailing-icon">
      {@render trailingIcon()}
    </div>
  {/if}
</div>

<style>
  .marlakit-input-wrap {
    display: inline-flex;
    align-items: center;
    width: 320px;
    height: 40px;
    background: #141414;
    border: 1px solid rgba(255, 255, 255, 0.14);
    border-radius: 0;
    padding: 0 12px;
    box-sizing: border-box;
    gap: 10px;
    transition: background-color 260ms cubic-bezier(0.22, 1, 0.36, 1), border-color 260ms cubic-bezier(0.22, 1, 0.36, 1);
    --wails-draggable: no-drag;
    user-select: text;
  }

  .marlakit-input-wrap:hover {
    background: #181818;
    border-color: rgba(255, 255, 255, 0.24);
  }

  .marlakit-input-wrap:focus-within {
    background: #1a1a1a;
    border-color: rgba(255, 255, 255, 0.48);
  }

  .marlakit-input-wrap.disabled {
    opacity: 0.45;
    pointer-events: none;
  }

  .input-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    color: rgba(255, 255, 255, 0.46);
  }

  .marlakit-input-field {
    flex: 1;
    width: 100%;
    height: 100%;
    background: transparent;
    border: none;
    outline: none;
    color: #ffffff;
    font-family: 'SF Pro', sans-serif;
    font-size: 14px;
    font-weight: 400;
    padding: 0;
    margin: 0;
  }

  .marlakit-input-field::placeholder {
    color: rgba(255, 255, 255, 0.36);
  }
</style>
