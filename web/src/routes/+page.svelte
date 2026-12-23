<script lang="ts">
  import "./page.css";
  import { getHealthz } from "#lib/api/client.ts";
  import { createQuery } from "@tanstack/svelte-query";

  // $state: local reactive state
  let autoRefresh = $state(false);

  // svelte-query: it takes a function return options so it can track $state reads.
  const health = createQuery(() => ({
    queryKey: ["healthz"],
    queryFn: () => getHealthz(),
    refetchInterval: autoRefresh ? 5_000 : false,
  }));

  // $derived: values computed from other reactive values
  const healthy = $derived(health.data?.status === "ok");
  // Drives the dot color through the data-status attribute in page.css
  const status = $derived(
    health.isPending ? "pending" : healthy ? "ok" : "down",
  );
  const label = $derived(
    health.isPending
      ? "Checking..."
      : health.isError
        ? "Server unreachable"
        : healthy
          ? "All systems go"
          : "Degraded",
  );

  // $effect: side effects that re-run when what they read changes
  $effect(() => {
    document.title = `Holdshelf · ${label}`;
  });
</script>

<main class="home">
  <header>
    <h1>Holdshelf</h1>
    <p>
      Your personal library hold shelf. Request ebooks and audiobooks, and
      Holdshelf finds them, grabs them, and has them waiting on your Kobo or
      Kindle.
    </p>
  </header>

  <section class="status-card" aria-live="polite">
    <div class="status">
      <span class="status-dot" data-status={status}></span>
      <span>{label}</span>
    </div>

    {#if health.data}
      <dl class="details">
        <dt>Version</dt>
        <dd>{health.data.version}</dd>
        <dt>Database</dt>
        <dd>{health.data.db}</dd>
      </dl>
    {:else if health.isError}
      <p class="error">{health.error.message}</p>
    {/if}

    <label class="refresh" for="refresh">
      <input id="refresh" type="checkbox" bind:checked={autoRefresh} />
      Refresh every 5 seconds
    </label>
  </section>

  <!-- TODO: search and requests UI goes here once the features exist. -->
</main>
