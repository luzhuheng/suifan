<template>
  <div class="app-container bg-gray-50 min-h-screen">
    <NavBar />
    <main class="container mx-auto px-8 py-10">
      <div class="flex flex-col md:flex-row md:items-center gap-3 mb-6">
        <select
          v-model="selectedSeasonKey"
          :disabled="loading"
          class="w-full md:w-80 border border-gray-300 rounded-lg px-3 py-2 bg-white focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:bg-gray-100 disabled:cursor-not-allowed"
        >
          <optgroup v-for="group in cascaderOptions" :key="group.year" :label="`${group.year}年`">
            <option v-for="season in group.seasons" :key="`${group.year}-${season}`" :value="`${group.year}-${season}`">
              {{ season }}季
            </option>
          </optgroup>
        </select>
        <button
          @click="fetchSeasonBangumi"
          :disabled="loading"
          class="!rounded-button whitespace-nowrap bg-blue-500 text-black px-4 py-2 rounded-lg hover:bg-blue-600 transition-colors duration-200 disabled:bg-gray-300 disabled:cursor-not-allowed"
        >
          {{ loading ? '加载中...' : '刷新当季番剧' }}
        </button>
      </div>
      <p v-if="errorMessage" class="text-red-500 mb-6">{{ errorMessage }}</p>

      <div v-if="groupedAnimeList.length > 0" class="space-y-10">
        <section v-for="group in groupedAnimeList" :key="group.category">
          <h3 class="text-xl font-bold text-gray-800 mb-4">{{ group.category }}</h3>
          <div v-if="group.items.length > 0" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
            <AnimeCard
              v-for="anime in group.items"
              :key="anime.id"
              :anime="anime"
              @click="openBangumi(anime.id)"
            />
          </div>
          <p v-else class="text-gray-500">此分类暂无作品</p>
        </section>
      </div>

      <div v-else-if="!loading" class="text-gray-500">
        暂无数据。
      </div>
    </main>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import NavBar from '../components/NavBar.vue';
import AnimeCard from '../components/AnimeCard.vue';
import type { Anime } from '../types/anime';

interface AnimeGroup {
  category: string;
  items: Anime[];
}

type SeasonStr = '春' | '夏' | '秋' | '冬';
interface SeasonGroup {
  year: number;
  seasons: SeasonStr[];
}

const groupedAnimeList = ref<AnimeGroup[]>([]);
const loading = ref(false);
const errorMessage = ref('');
const router = useRouter();

const getSeasonByMonth = (month: number): SeasonStr => {
  if (month >= 1 && month <= 3) {
    return '冬';
  }
  if (month >= 4 && month <= 6) {
    return '春';
  }
  if (month >= 7 && month <= 9) {
    return '夏';
  }
  if (month >= 10 && month <= 12) {
    return '秋';
  }
  return '冬';
};

const currentQuery = computed(() => {
  const now = new Date();
  const year = now.getFullYear();
  const month = now.getMonth() + 1;
  const seasonStr = getSeasonByMonth(month);
  return { year, seasonStr };
});

const seasonToIndex: Record<SeasonStr, number> = {
  冬: 0,
  春: 1,
  夏: 2,
  秋: 3
};

const indexToSeason: SeasonStr[] = ['冬', '春', '夏', '秋'];
const startYear = 2014;

const cascaderOptions = computed<SeasonGroup[]>(() => {
  const groups: SeasonGroup[] = [];
  const currentSeasonIndex = seasonToIndex[currentQuery.value.seasonStr];

  for (let year = currentQuery.value.year; year >= startYear; year -= 1) {
    const seasons = year === currentQuery.value.year
      ? indexToSeason.slice(0, currentSeasonIndex + 1)
      : indexToSeason;
    groups.push({ year, seasons });
  }

  return groups;
});

const selectedSeasonKey = ref(`${currentQuery.value.year}-${currentQuery.value.seasonStr}`);

const selectedQuery = computed(() => {
  const [yearStr, seasonRaw] = selectedSeasonKey.value.split('-');
  const parsedYear = Number(yearStr);
  const year = Number.isNaN(parsedYear) ? currentQuery.value.year : parsedYear;
  const seasonStr = indexToSeason.includes(seasonRaw as SeasonStr) ? (seasonRaw as SeasonStr) : currentQuery.value.seasonStr;
  return { year, seasonStr };
});

const parseMikanHtml = (htmlText: string): AnimeGroup[] => {
  const parser = new DOMParser();
  const doc = parser.parseFromString(htmlText, 'text/html');
  const groups: AnimeGroup[] = [];
  const sections = doc.querySelectorAll('.sk-bangumi');

  sections.forEach((section) => {
    const category = section.querySelector('.row')?.textContent?.trim() || '未分类';
    const dedupeMap = new Map<string, Anime>();
    const items = section.querySelectorAll('li');

    items.forEach((item) => {
      const span = item.querySelector('span[data-bangumiid]');
      const titleNode = item.querySelector('.an-text');
      const dateNode = item.querySelector('.date-text');
      const bangumiId = span?.getAttribute('data-bangumiid')?.trim() || '';

      if (!bangumiId || !titleNode) {
        return;
      }

      const coverPath = span?.getAttribute('data-src') || '';
      const coverImage = coverPath.startsWith('http') ? coverPath : `https://mikanani.me${coverPath}`;
      const title = titleNode.getAttribute('title')?.trim() || titleNode.textContent?.trim() || '未命名番剧';
      const lastUpdated = dateNode?.textContent?.trim() || '未知更新时间';

      if (!dedupeMap.has(bangumiId)) {
        dedupeMap.set(bangumiId, {
          id: bangumiId,
          title,
          description: '',
          coverImage,
          lastUpdated,
          status: 'active',
          episodes: []
        });
      }
    });

    groups.push({
      category,
      items: Array.from(dedupeMap.values())
    });
  });

  return groups;
};

const fetchSeasonBangumi = async () => {
  loading.value = true;
  errorMessage.value = '';

  try {
    const params = new URLSearchParams({
      year: String(selectedQuery.value.year),
      seasonStr: selectedQuery.value.seasonStr
    });
    const url = `/api/mikan/bangumi/coverflow?${params.toString()}`;
    const response = await fetch(url, { method: 'GET' });

    if (!response.ok) {
      throw new Error(`请求失败：${response.status}`);
    }

    const htmlText = await response.text();
    groupedAnimeList.value = parseMikanHtml(htmlText);
  } catch (error) {
    groupedAnimeList.value = [];
    errorMessage.value = error instanceof Error ? error.message : '请求失败';
  } finally {
    loading.value = false;
  }
};

const openBangumi = (bangumiId: string) => {
  router.push({ name: 'MikanBangumi', params: { id: bangumiId } });
};

watch(selectedSeasonKey, () => {
  fetchSeasonBangumi();
}, { immediate: true });
</script>

<style scoped>
.app-container {
  min-width: 100%;
  min-height: 100vh;
}
</style>
