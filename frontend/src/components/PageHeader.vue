<template>
  <div class="w-full bg-[#232b2f] flex-between">
    <div class="max-w-[1340px] w-full py-2 flex justify-end xs:justify-between items-center flex-grow mx-4 md:mx-8 xl:mx-auto">
      <section class="hidden xs:flex gap-2">
        <router-link to="/">
          <img
            alt="Website Logo"
            class="w-16 aspect-square"
            src="@/assets/images/website-logo.png"
          >
        </router-link>
      </section>
    </div>
  </div>
</template>

<script>

  export default {
    name: "PageHeader",
  }
</script>

<style scoped>

</style>