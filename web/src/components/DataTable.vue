<!-- components/common/DataTable.vue -->
<template>
  <div class="dsp-dt" :class="lite ? 'flex flex-col gap-2' : 'flex flex-col gap-5'">

    <!-- Top controls bar -->
    <div v-if="!lite" class="dt-toolbar flex flex-col md:flex-row md:items-center md:justify-between gap-3 overflow-visible">
      <!-- Row 1 (mobile) / Left (md+): filter / columns / reset -->
      <div
        v-if="filtersConfig?.length"
        class="dt-toolbar-row flex w-full items-stretch gap-2 order-1 md:w-auto md:flex-wrap"
      >
        <button
            type="button"
            class="btn btn-sm h-10 min-h-10 btn-primary gap-1.5 flex-1 md:flex-none min-w-0 justify-center"
            @click="openFiltersModal"
        >
          <FunnelIcon class="h-4 w-4 shrink-0" />
          <span class="truncate">{{ t('table.filters') }}</span>
          <span v-if="narrowingFilterCount" class="badge badge-sm badge-primary border-none shrink-0">
            {{ narrowingFilterCount }}
          </span>
        </button>

        <button
          type="button"
          class="btn btn-sm h-10 min-h-10 btn-primary gap-1.5 flex-1 md:flex-none min-w-0 justify-center"
          @click="openColumnsModal"
        >
          <ViewColumnsIcon class="h-4 w-4 shrink-0" />
          <span class="truncate">{{ t('table.columns') }}</span>
          <span v-if="enabledColumnKeys.length && enabledColumnKeys.length < columns.length" class="badge badge-sm badge-primary border-none shrink-0">
            {{ enabledColumnKeys.length }}/{{ columns.length }}
          </span>
        </button>

        <button
          v-if="narrowingFilterCount > 0"
          type="button"
          class="btn btn-sm h-10 min-h-10 btn-error btn-outline gap-1.5 flex-1 md:flex-none min-w-0 justify-center"
          @click="resetFilters"
        >
          <XMarkIcon class="h-4 w-4 shrink-0" />
          <span class="truncate md:hidden">{{ t('table.resetFiltersShort') }}</span>
          <span class="hidden md:inline">{{ t('table.resetFilters') }}</span>
        </button>
      </div>

      <!-- Row 2 (mobile) / Right (md+): limit + auto-refresh + refresh -->
      <div class="dt-toolbar-row flex w-full items-stretch gap-2 order-2 md:w-auto md:flex-nowrap md:ml-auto">
        <!-- Limit -->
        <div
          v-if="!props.hidePagination"
          class="dt-control h-10 flex min-w-0 flex-1 items-stretch border border-base-content/10 rounded-lg bg-base-200/50 backdrop-blur-sm md:flex-none"
        >
          <span class="flex items-center px-2 md:px-3 text-xs uppercase tracking-wider text-base-content/60 select-none border-r border-base-content/10 shrink-0">
            {{ t('table.limit') }}
          </span>
          <input
              type="number"
              v-model.number="limit"
              min="1"
              max="100"
              :disabled="typeof props.fixedLimit === 'number'"
              class="bg-transparent outline-none focus:bg-primary/5 w-full min-w-0 max-w-16 h-full text-center font-mono text-sm rounded-r-lg md:w-16"
          />
        </div>

        <!-- Auto-refresh interval -->
        <div
          v-if="!props.disableAutoRefresh"
          class="dt-control dt-control--refresh flex min-h-10 min-w-0 flex-1 items-stretch border border-base-content/10 rounded-lg bg-base-200/50 backdrop-blur-sm md:flex-none"
        >
          <span class="flex h-10 items-center px-2 md:px-3 text-xs uppercase tracking-wider text-base-content/60 select-none border-r border-base-content/10 gap-1 shrink-0">
            <ArrowPathIcon class="h-3.5 w-3.5 shrink-0" :class="{ 'animate-spin': loading }" />
            <span class="hidden md:inline">{{ t('table.autoRefresh') }}</span>
          </span>
          <div class="dt-refresh-pick" @click.stop>
            <button type="button" class="dt-refresh-native" @click="refreshOpen = !refreshOpen">
              {{ refreshInterval.title }}
            </button>
            <div v-if="refreshOpen" class="dt-refresh-menu">
              <button
                v-for="opt in refreshIntervalOptions"
                :key="opt.value"
                type="button"
                class="dt-refresh-option"
                :class="{ 'is-on': opt.value === refreshInterval.value }"
                @click="chooseRefresh(opt)"
              >
                {{ opt.title }}
              </button>
            </div>
          </div>
        </div>

        <!-- Refresh button -->
        <button
          type="button"
          class="btn btn-sm h-10 min-h-10 btn-primary gap-1.5 flex-1 md:flex-none min-w-0 justify-center"
          :disabled="loading"
          :title="t('table.refresh') ?? 'Refresh'"
          @click="refresh"
        >
          <ArrowPathIcon class="h-4 w-4 shrink-0" :class="{ 'animate-spin': loading }" />
          <span class="truncate">{{ t('table.refresh') ?? 'Refresh' }}</span>
        </button>
      </div>
    </div>

    <div
      v-if="!lite && activeFilterChips.length"
      class="dt-active-filters"
      :aria-label="t('table.activeFilters')"
    >
      <span v-for="chip in activeFilterChips" :key="chip.key" class="dt-active-filters__item">
        <span class="dt-active-filters__label">{{ chip.label }}</span>
        <span class="dt-active-filters__value" :title="chip.value">{{ chip.value }}</span>
      </span>
    </div>

    <!-- Модальное окно: чекбоксы выбора фильтров + инпуты (адаптивно) -->
    <dialog :open="filtersModalOpen" class="modal filters-modal">
      <div class="modal-box filters-modal-box w-11/12 max-w-2xl h-auto !max-h-none overflow-visible p-2.5 sm:p-4">
        <h3 class="font-semibold text-xs sm:text-sm mb-0.5 shrink-0">{{ t('table.chooseFilters') }}</h3>
        <p class="text-[10px] sm:text-[11px] text-base-content/60 mb-2.5 shrink-0">{{ t('table.chooseFiltersHint') }}</p>

        <div class="space-y-2 pr-1 -mr-1">
          <section
            v-for="group in groupedFilters"
            :key="group.key || 'default'"
            class="space-y-1.5"
          >
            <!-- Заголовок группы (кнопка-аккордеон). Для дефолтной (без group) — не рендерим. -->
            <button
              v-if="group.label && hasGroupedFilters && group.key"
              type="button"
              class="filters-group-toggle"
              :aria-expanded="!isGroupCollapsed(group.key)"
              @click="toggleGroup(group.key)"
            >
              <ChevronRightIcon
                class="filters-group-chevron h-3 w-3 transition-transform"
                :class="{ 'rotate-90': !isGroupCollapsed(group.key) }"
              />
              <span class="filters-group-label">{{ group.label }}</span>
              <span
                v-if="groupActiveCount(group) > 0"
                class="filters-group-badge"
              >{{ groupActiveCount(group) }}</span>
              <span class="filters-group-divider" />
            </button>

            <div
              v-show="!group.key || !isGroupCollapsed(group.key)"
              class="space-y-1.5"
            >
              <div
                v-for="filter in group.items"
                :key="filter.key"
                class="flex flex-col gap-1 sm:gap-1.5 p-2 sm:p-2.5 rounded-md bg-base-300/40 shadow-sm"
                :class="{ 'cursor-pointer': !isFilterRequired(filter) }"
                @click="onOptionalFilterRowClick(filter, $event)"
              >
                <!-- Строка: чекбокс (если не обязательный) + лейбл -->
                <div class="flex flex-wrap items-center gap-1.5 shrink-0">
                  <label
                    v-if="!isFilterRequired(filter)"
                    class="flex items-center gap-1.5 cursor-pointer flex-shrink-0"
                  >
                    <input
                      type="checkbox"
                      :checked="modalSelectedKeys.includes(filter.key)"
                      class="chk"
                      @change="toggleFilterKey(filter.key, ($event.target as HTMLInputElement).checked)"
                    />
                    <span class="font-medium text-[11px] sm:text-xs">{{ filter.label || filter.key }}</span>
                  </label>
                  <template v-else>
                    <span class="font-medium text-[11px] sm:text-xs">{{ filter.label || filter.key }}</span>
                    <span class="badge badge-xs badge-ghost !text-[9px] !h-3.5 !px-1.5">{{ t('table.required') }}</span>
                  </template>
                </div>

                <!-- Инпут (всегда показываем для обязательных; для опциональных — если включён) -->
                <div
                  v-if="isFilterRequired(filter) || modalSelectedKeys.includes(filter.key)"
                  class="filter-row-controls w-full min-w-0 text-xs"
                >
                  <input
                    v-if="filter.type === 'text'"
                    v-model="modalDraftFilters[filter.key]"
                    :placeholder="filter.placeholder"
                    type="text"
                    class="input-field w-full min-w-0 text-xs"
                  />
                  <template v-else-if="filter.type === 'date'">
                    <VueDatePicker
                      v-model="modalDraftFilters[filter.key]"
                      range
                      inline
                      :multi-calendars="filterModalDateTwoMonths ? 2 : false"
                      :time-config="modalDatePickerTimeConfig"
                      :auto-apply="true"
                      :focus-start-date="false"
                      :transitions="false"
                      :dark="isDark"
                      :formats="modalDatePickerFormats"
                      :min-date="resolveFilterDateBound(filter.minDate)"
                      :max-date="resolveFilterDateBound(filter.maxDate)"
                      class="w-full rounded-md dsp-datepicker mindad-datepicker mindad-datepicker--modal-inline"
                    />
                  </template>
                  <multiselect
                    v-else-if="filter.type === 'multiselect'"
                    v-model="modalDraftFilters[filter.key]"
                    :options="translatedOptions(filter)"
                    :multiple="true"
                    :max="filter.multiselectMax"
                    class="dsp-multiselect w-full min-w-0 text-xs"
                    :closeOnSelect="false"
                    :show-labels="false"
                    :internal-search="!filter.searchParam"
                    label="title"
                    :searchable="true"
                    track-by="value"
                    :placeholder="filter.placeholder || t('table.selectPlaceholder')"
                    :hide-selected="true"
                    :contentWrapperClass="'w-full'"
                    open-direction="below"
                    :loading="isOptionsSearching(filter)"
                    :disabled="isOptionsLoading(filter)"
                    @search-change="(q: string) => onFilterSearch(filter, q)"
                  >
                    <template #noResult>
                      <span>{{ t('table.noResult') }}</span>
                    </template>
                  </multiselect>
                  <multiselect
                    v-else
                    v-model="modalDraftFilters[filter.key]"
                    :options="translatedOptions(filter)"
                    :multiple="false"
                    class="dsp-multiselect w-full min-w-0 text-xs"
                    :closeOnSelect="true"
                    :allow-empty="filter.type !== 'sort'"
                    :show-labels="false"
                    :internal-search="!filter.searchParam"
                    label="title"
                    :searchable="!!filter.searchParam"
                    open-direction="below"
                    :maxHeight="-1"
                    track-by="value"
                    :placeholder="filter.placeholder || t('table.selectPlaceholder')"
                    :hide-selected="true"
                    :contentWrapperClass="'w-full z-40'"
                    :loading="isOptionsSearching(filter)"
                    :disabled="isOptionsLoading(filter)"
                    @search-change="(q: string) => onFilterSearch(filter, q)"
                  />
                </div>
              </div>
            </div>
          </section>
        </div>

        <div class="dt-modal-actions">
          <button type="button" class="btn btn-ghost" @click="filtersModalOpen = false">
            {{ t('common.cancel') }}
          </button>
          <button type="button" class="btn btn-primary" @click="applyFiltersModal">
            {{ t('common.save') }}
          </button>
        </div>
      </div>
      <form method="dialog" class="modal-backdrop">
        <button type="submit" @click="filtersModalOpen = false">close</button>
      </form>
    </dialog>

    <!-- Модалка выбора видимых колонок (desktop) -->
    <dialog :open="columnsModalOpen" class="modal columns-modal">
      <div class="modal-box w-11/12 max-w-md h-auto !max-h-none overflow-visible flex flex-col p-4 sm:p-6">
        <h3 class="font-bold text-lg sm:text-xl mb-2 shrink-0">
          {{ t('table.chooseColumns') }}
        </h3>
        <p class="text-sm text-base-content/70 mb-4 shrink-0">
          {{ t('table.chooseColumnsHint') }}
        </p>

        <div class="space-y-2">
          <label
            v-for="col in columns"
            :key="col.key"
            class="flex items-center gap-3 cursor-pointer p-2 rounded-md hover:bg-base-200/70"
          >
            <input
              type="checkbox"
              class="chk"
              :checked="modalColumnKeys.includes(col.key)"
              @change="toggleColumnKey(col.key, ($event.target as HTMLInputElement).checked)"
            />
            <span class="text-sm">{{ col.header }}</span>
          </label>
        </div>

        <div class="dt-modal-actions">
          <button type="button" class="btn btn-ghost" @click="columnsModalOpen = false">
            {{ t('common.cancel') }}
          </button>
          <button type="button" class="btn btn-primary" @click="applyColumnsModal">
            {{ t('common.save') }}
          </button>
        </div>
      </div>
      <form method="dialog" class="modal-backdrop">
        <button type="submit" @click="columnsModalOpen = false">close</button>
      </form>
    </dialog>

    <!-- Загрузка: один скелетон всей области таблицы (без сетки «ячеек») -->
    <div
      v-if="loading"
      class="w-full overflow-hidden"
      :class="lite ? 'rounded-md' : 'rounded-xl'"
      aria-busy="true"
    >
      <div class="md:hidden space-y-3">
        <div
            v-for="n in (lite ? 2 : 3)"
            :key="`sk-m-${n}`"
            :class="lite
            ? 'rounded-md border border-base-content/10 bg-base-200/60 p-2 space-y-2'
            : 'rounded-xl border border-base-content/5 bg-base-200/60 backdrop-blur-sm p-4 space-y-3'"
        >
          <div :class="lite ? 'skeleton h-3 w-1/3 bg-base-300' : 'skeleton h-4 w-1/3 bg-base-300'"></div>
          <div :class="lite ? 'skeleton h-3 w-full bg-base-300' : 'skeleton h-4 w-full bg-base-300'"></div>
          <div :class="lite ? 'skeleton h-3 w-2/3 bg-base-300' : 'skeleton h-4 w-2/3 bg-base-300'"></div>
        </div>
      </div>
      <div
        class="max-md:hidden w-full border-0 bg-base-300/40 border border-base-content/60 flex gap-3 flex-col p-3 backdrop-blur-sm"
        :class="lite ? 'min-h-fit' : 'min-h-fit'"
      >
        <div
            :class="lite ? 'skeleton h-3 w-full bg-base-300' : 'skeleton h-5 w-full bg-base-300'"
            v-for="n in (lite ? 2 : 6)"
            :key="`sk-m-${n}`"
        ></div>
      </div>
    </div>

    <!-- Десктоп таблица -->
    <div
      v-if="!loading"
      :class="lite ? '' : 'rounded-xl overflow-hidden'"
    >
      <div
        v-if="items.length > 0"
        class="max-md:hidden overflow-x-auto"
        :class="lite ? '' : 'bg-base-300/60 backdrop-blur-sm'"
      >
        <table
          class="w-full"
          :class="lite ? 'table table-xs' : 'table table-sm'"
        >
          <thead>
            <tr
              class="text-base-content/80"
              :class="lite ? 'bg-base-200/40' : 'bg-base-200/45'"
            >
              <th
                v-if="showSeriesSelection"
                class="border-b border-base-content/10 w-10 px-2 py-3 text-center"
                :class="lite ? 'px-1.5 py-1.5' : ''"
                scope="col"
              >
                <span class="sr-only">{{ t('exchange.dashboard.statistic.chart.select_series', 'График') }}</span>
              </th>
              <th
                v-if="subrowEnabled"
                class="border-b border-base-content/10"
                :class="lite ? 'w-6 px-1.5 py-1.5' : 'w-8 px-2 py-3'"
                aria-hidden="true"
              ></th>
              <th
                v-for="col in visibleColumns"
                :key="col.key"
                :draggable="!lite"
                class="text-left font-semibold uppercase tracking-wider border-b border-base-content/10 whitespace-nowrap"
                :class="[
                  col.headerClass,
                  lite ? 'px-2 py-1.5 text-[10px]' : 'px-4 py-3 text-[11px]',
                  lite ? '' : headerDndClass(col.key)
                ]"
                @dragstart="!lite && onHeaderDragStart(col.key, $event)"
                @dragover.prevent="!lite && onHeaderDragOver(col.key, $event)"
                @dragleave="!lite && onHeaderDragLeave(col.key)"
                @drop.prevent="!lite && onHeaderDrop(col.key, $event)"
                @dragend="!lite && onHeaderDragEnd()"
              >
                <span
                  class="inline-flex min-w-0 items-center gap-1"
                  :class="isColumnSortable(col) ? 'cursor-pointer' : ''"
                  @click.stop="isColumnSortable(col) && toggleColumnSort(col.key)"
                >
                  <ChevronUpIcon v-if="isColumnSortable(col) && clientSortKey === col.key && clientSortAsc" class="h-3.5 w-3.5 shrink-0 opacity-80" />
                  <ChevronDownIcon v-else-if="isColumnSortable(col) && clientSortKey === col.key && !clientSortAsc" class="h-3.5 w-3.5 shrink-0 opacity-80" />
                  <ArrowsUpDownIcon v-else-if="isColumnSortable(col)" class="h-3.5 w-3.5 shrink-0 opacity-40" />
                  <span class="truncate">{{ col.header }}</span>
                </span>
              </th>
              <th
                v-if="actions?.length && !lite"
                class="text-right px-4 py-3 text-[11px] font-semibold uppercase tracking-wider border-b border-base-content/10 whitespace-nowrap"
              >
                {{t('actions.title')}}
              </th>
            </tr>
          </thead>
          <tbody>
            <template
              v-for="item in displayedItems"
              :key="rowKey ? (item as any)[rowKey] : (item as any).id"
            >
            <tr
              class="group transition-colors hover:bg-primary/5 border-b last:border-b-0 border-base-content/5"
              :class="[lite ? '' : 'odd:bg-base-300/30 even:bg-base-300/10', rowClickable ? 'cursor-pointer' : '']"
              @click="onRowClick($event, item)"
            >
              <td
                v-if="showSeriesSelection"
                class="align-middle text-center"
                :class="lite ? 'px-1.5 py-1' : 'px-2 py-3'"
                @click.stop
              >
                <input
                  type="checkbox"
                  class="chk align-middle"
                  :checked="isSeriesKeyChecked(item)"
                  @change="onSeriesCheckboxChange(item, ($event.target as HTMLInputElement).checked)"
                />
              </td>
              <td
                v-if="subrowEnabled"
                class="align-middle"
                :class="lite ? 'w-6 px-1.5 py-1' : 'w-8 px-2 py-3'"
              >
                <button
                  type="button"
                  class="btn btn-ghost btn-xs btn-square"
                  :aria-expanded="isSubrowExpanded(item)"
                  :aria-label="t('table.toggleSubrow', 'Развернуть')"
                  @click.stop="toggleSubrow(item)"
                >
                  <ChevronRightIcon
                    class="h-4 w-4 transition-transform"
                    :class="{ 'rotate-90': isSubrowExpanded(item) }"
                  />
                </button>
              </td>
              <td
                v-for="col in visibleColumns"
                :key="col.key"
                  :class="[
                  col.class ? col.class : 'whitespace-normal break-words',
                  'align-middle',
                  lite ? 'px-2 py-1.5' : 'px-4 py-3'
                ]"
              >
                <slot v-if="hasColumnSlot(col.key)" :name="col.key" :item="item">
                  <span class="font-mono text-xs text-base-content/90">{{ resolveValue(item, col.key) }}</span>
                </slot>
                <template v-else-if="col.type === 'mediafile'">
                  <div class="w-36 relative">
                    <img
                      v-if="mediaCellKind(item, col) === 'image' && mediaCellUrl(item, col)"
                      :src="mediaCellUrl(item, col)"
                      alt="media preview"
                      class="w-36 h-20 object-cover rounded-md border border-base-content/10 cursor-pointer transition-transform group-hover:scale-[1.02]"
                      @click="openMediaPreview(item, col)"
                    />
                    <video
                      v-else-if="mediaCellKind(item, col) === 'video' && mediaCellUrl(item, col)"
                      :src="mediaCellUrl(item, col)"
                      preload="metadata"
                      class="w-36 h-20 rounded-md border border-base-content/10 bg-black cursor-pointer transition-transform group-hover:scale-[1.02]"
                      @click="openMediaPreview(item, col)"
                    />
                    <audio
                      v-else-if="mediaCellKind(item, col) === 'audio' && mediaCellUrl(item, col)"
                      :src="mediaCellUrl(item, col)"
                      preload="metadata"
                      class="w-36 cursor-pointer"
                      @click="openMediaPreview(item, col)"
                    />
                    <span v-else class="font-mono text-xs text-base-content/40">—</span>
                    <span
                      v-if="mediaCellCount(item, col) > 1"
                      class="badge badge-primary badge-sm absolute top-1 right-1 shadow"
                    >
                      {{ mediaCellCount(item, col) }}
                    </span>
                  </div>
                </template>
                <template v-else>
                  <span class="font-mono text-xs text-base-content/90">{{ resolveValue(item, col.key) }}</span>
                </template>
              </td>
              <td v-if="actions?.length && !lite" class="px-4 py-3 align-middle min-w-[160px] text-right">
                <slot name="actions" :item="item">
                  <button
                    type="button"
                    class="btn btn-xs btn-ghost gap-1"
                    :class="{ 'bg-base-300/70 text-base-content': isActionsOpenFor(item) }"
                    @click.stop="toggleActionsMenu($event, item)"
                  >
                    <span>{{t('actions.title')}}</span>
                    <EllipsisHorizontalIcon class="h-4 w-4" />
                  </button>
                </slot>
              </td>
            </tr>
            <tr
              v-if="subrowEnabled && isSubrowExpanded(item)"
              class="bg-base-200/50 border-b last:border-b-0 border-base-content/5"
            >
              <td :colspan="subrowColspan" class="px-0 py-0 align-top">
                <div v-if="getSubrowEntry(item).loading" class="flex items-center gap-2 text-xs text-base-content/70">
                  <span class="loading loading-spinner loading-xs text-primary"></span>
                  <span>{{ t('table.loading', 'Загрузка…') }}</span>
                </div>
                <div v-else-if="getSubrowEntry(item).error" class="alert alert-error text-xs py-2">
                  <span class="truncate">{{ getSubrowEntry(item).error }}</span>
                  <button
                    type="button"
                    class="btn btn-xs btn-ghost ml-auto"
                    @click="reloadSubrow(item)"
                  >
                    {{ t('table.retry', 'Повторить') }}
                  </button>
                </div>
                <slot
                  v-else
                  name="subrow"
                  :item="item"
                  :data="getSubrowEntry(item).data"
                  :loading="getSubrowEntry(item).loading"
                  :error="getSubrowEntry(item).error"
                  :reload="() => reloadSubrow(item)"
                >
                  <pre class="text-[11px] text-base-content/60 overflow-auto">{{ getSubrowEntry(item).data }}</pre>
                </slot>
              </td>
            </tr>
            </template>
          </tbody>
        </table>
      </div>

      <!-- Мобильные карточки -->
      <div
        v-if="items.length > 0"
        class="md:hidden"
        :class="lite ? 'space-y-1.5 p-0' : 'space-y-3 p-0'"
      >
        <div
          v-for="item in displayedItems"
          :key="rowKey ? (item as any)[rowKey] : (item as any).id"
          :class="[
            lite
              ? 'rounded-md border border-base-content/10 p-2'
              : 'bg-base-200/60 backdrop-blur rounded-xl shadow-md border border-base-content/5 p-4',
            rowClickable ? 'cursor-pointer' : '',
          ]"
          @click="onRowClick($event, item)"
        >
          <slot name="mobile-card" :item="item">
            <div class="divide-y divide-base-content/5 text-sm">
              <div v-if="showSeriesSelection" class="flex items-center justify-between gap-2 py-2 first:pt-0">
                <span class="text-[10px] uppercase tracking-wider text-base-content/50 font-semibold">
                  {{ t('exchange.dashboard.statistic.chart.select_series', 'График') }}
                </span>
                <input
                  type="checkbox"
                  class="chk"
                  :checked="isSeriesKeyChecked(item)"
                  @change="onSeriesCheckboxChange(item, ($event.target as HTMLInputElement).checked)"
                />
              </div>
              <div v-for="col in visibleColumns" :key="col.key" class="grid grid-cols-3 gap-3 py-2 first:pt-0 last:pb-0">
                <div
                  class="col-span-1 flex min-w-0 items-center gap-1 self-center text-[10px] font-semibold uppercase tracking-wider text-base-content/50"
                  :class="isColumnSortable(col) ? 'cursor-pointer' : ''"
                  @click.stop="isColumnSortable(col) && toggleColumnSort(col.key)"
                >
                  <ChevronUpIcon v-if="isColumnSortable(col) && clientSortKey === col.key && clientSortAsc" class="h-3 w-3 shrink-0 opacity-80" />
                  <ChevronDownIcon v-else-if="isColumnSortable(col) && clientSortKey === col.key && !clientSortAsc" class="h-3 w-3 shrink-0 opacity-80" />
                  <ArrowsUpDownIcon v-else-if="isColumnSortable(col)" class="h-3 w-3 shrink-0 opacity-40" />
                  <span class="truncate">{{ col.header }}</span>
                </div>
                <div class="col-span-2 break-all">
                  <slot v-if="hasColumnSlot(col.key)" :name="col.key" :item="item">
                    <span class="font-mono text-xs">{{ resolveValue(item, col.key) }}</span>
                  </slot>
                  <template v-else-if="col.type === 'mediafile'">
                    <div class="w-36 relative">
                      <img
                        v-if="mediaCellKind(item, col) === 'image' && mediaCellUrl(item, col)"
                        :src="mediaCellUrl(item, col)"
                        alt="media preview"
                        class="w-36 h-20 object-cover rounded-md border border-base-content/10 cursor-pointer"
                        @click="openMediaPreview(item, col)"
                      />
                      <video
                        v-else-if="mediaCellKind(item, col) === 'video' && mediaCellUrl(item, col)"
                        :src="mediaCellUrl(item, col)"
                        preload="metadata"
                        class="w-36 h-20 rounded-md border border-base-content/10 bg-black cursor-pointer"
                        @click="openMediaPreview(item, col)"
                      />
                      <audio
                        v-else-if="mediaCellKind(item, col) === 'audio' && mediaCellUrl(item, col)"
                        :src="mediaCellUrl(item, col)"
                        preload="metadata"
                        class="w-36 cursor-pointer"
                        @click="openMediaPreview(item, col)"
                      />
                      <span v-else class="font-mono text-xs text-base-content/40">—</span>
                      <span
                        v-if="mediaCellCount(item, col) > 1"
                        class="badge badge-primary badge-sm absolute top-1 right-1"
                      >
                        {{ mediaCellCount(item, col) }}
                      </span>
                    </div>
                  </template>
                  <template v-else>
                    <span class="font-mono text-xs">{{ resolveValue(item, col.key) }}</span>
                  </template>
                </div>
              </div>
              <div v-if="actions?.length && !lite" class="flex flex-wrap gap-2 pt-3">
                <button
                    v-for="action in visibleActions(item)"
                    :key="actionKey(action)"
                    type="button"
                    class="dt-mini"
                    :class="{ 'dt-mini--danger': isDestructiveActionClass(actionClass(action, item)) }"
                    @click.stop="action.handler(item)"
                >
                  {{ actionText(action, item) }}
                </button>
              </div>
              <div v-if="subrowEnabled" class="flex my-2">
                <button
                    type="button"
                    class="btn btn-primary btn-xs w-full"
                    :aria-expanded="isSubrowExpanded(item)"
                    :aria-label="t('table.toggleSubrow', 'Развернуть')"
                    @click.stop="toggleSubrow(item)"
                >
                  {{t('table.toggleSubrow', 'Развернуть')}}
                  <ChevronRightIcon
                      class="h-4 w-4 transition-transform"
                      :class="{ 'rotate-90': isSubrowExpanded(item) }"
                  />
                </button>
              </div>
            </div>

          </slot>

          <div
            v-if="subrowEnabled && isSubrowExpanded(item)"
            class=""
          >
            <div v-if="getSubrowEntry(item).loading" class="flex items-center gap-2 text-xs text-base-content/70">
              <span class="loading loading-spinner loading-xs text-primary"></span>
              <span>{{ t('table.loading', 'Загрузка…') }}</span>
            </div>
            <div v-else-if="getSubrowEntry(item).error" class="alert alert-error text-xs py-2">
              <span class="truncate">{{ getSubrowEntry(item).error }}</span>
              <button
                type="button"
                class="btn btn-xs btn-ghost ml-auto"
                @click="reloadSubrow(item)"
              >
                {{ t('table.retry', 'Повторить') }}
              </button>
            </div>
            <slot
              v-else
              name="subrow"
              :item="item"
              :data="getSubrowEntry(item).data"
              :loading="getSubrowEntry(item).loading"
              :error="getSubrowEntry(item).error"
              :reload="() => reloadSubrow(item)"
            >
              <pre class="text-[11px] text-base-content/60 overflow-auto">{{ getSubrowEntry(item).data }}</pre>
            </slot>
          </div>
        </div>
      </div>

      <!-- Пусто -->
      <div
        v-if="items.length === 0"
        class="text-center"
        :class="lite ? 'py-3 px-2 text-xs text-base-content/55' : 'bg-base-300/40 backdrop-blur-sm py-16 px-6'"
      >
        <slot name="empty">
          <template v-if="lite">
            {{ emptyText || t('table.noResult') }}
          </template>
          <div v-else class="flex flex-col items-center gap-3 text-base-content/60">
            <div class="rounded-full bg-base-content/5 p-4">
              <InboxIcon class="h-10 w-10 opacity-60" />
            </div>
            <div class="text-sm">{{ emptyText || t('table.noResult') }}</div>
          </div>
        </slot>
      </div>

      <div v-if="pagingMode === 'more' && hasNextPage && items.length > 0" class="dt-load-more">
        <button
          type="button"
          class="btn btn-sm btn-ghost"
          :disabled="loadingMore || loading"
          @click="loadNextPage"
        >
          {{ loadingMore ? t('table.loadingMore') : t('table.loadMore') }}
        </button>
      </div>
    </div>

    <!-- Пагинация -->
    <div v-if="!props.hidePagination && !lite" class="flex flex-col-reverse md:flex-row md:items-center md:justify-between gap-3 mt-1">
      <!-- Pages info -->
      <div class="text-xs md:text-sm text-base-content/60 text-center md:text-left">
        <template v-if="pagingMode === 'more'">
          {{ t('table.shownOf', { shown: items.length, total }) }}
        </template>
        <template v-else>
          {{ t('table.pageOf', { page, total: totalPages }) }}
          <span v-if="total > 0" class="hidden md:inline">· <span class="font-mono">{{ total }}</span></span>
        </template>
      </div>

      <!-- Pagination controls -->
      <div class="flex items-center justify-center md:justify-end gap-2 flex-wrap">
        <div v-if="loadMoreEnabled" class="join">
          <button
            type="button"
            class="join-item btn btn-sm"
            :class="pagingMode === 'pages' ? 'btn-primary pointer-events-none' : 'btn-ghost'"
            @click="setPagingMode('pages')"
          >
            {{ t('table.pagingPages') }}
          </button>
          <button
            type="button"
            class="join-item btn btn-sm"
            :class="pagingMode === 'more' ? 'btn-primary pointer-events-none' : 'btn-ghost'"
            @click="setPagingMode('more')"
          >
            {{ t('table.pagingMore') }}
          </button>
        </div>

        <template v-if="pagingMode === 'pages'">
        <!-- Prev/Next + pages -->
        <div class="join">
          <button
              type="button"
              class="join-item btn btn-sm btn-ghost px-2"
              :disabled="page <= 1"
              aria-label="First page"
              @click="setPage(1)"
          >
            <ChevronDoubleLeftIcon class="h-4 w-4" />
          </button>
          <button
              type="button"
              class="join-item btn btn-sm btn-ghost px-2"
              :disabled="page <= 1"
              aria-label="Previous page"
              @click="prevPage"
          >
            <ChevronLeftIcon class="h-4 w-4" />
          </button>

          <template v-for="(tok, idx) in pageTokens" :key="`${tok}-${idx}`">
            <span v-if="tok === '…'" class="join-item flex items-center px-2 text-xs opacity-60 select-none">…</span>
            <button
                v-else
                type="button"
                class="join-item btn btn-sm min-w-9"
                :class="Number(tok) === page ? 'btn-primary pointer-events-none' : 'btn-ghost'"
                :aria-current="Number(tok) === page ? 'page' : undefined"
                @click="setPage(Number(tok))"
            >
              {{ tok }}
            </button>
          </template>

          <button
              type="button"
              class="join-item btn btn-sm btn-ghost px-2"
              :disabled="!hasNextPage"
              aria-label="Next page"
              @click="nextPage"
          >
            <ChevronRightIcon class="h-4 w-4" />
          </button>
          <button
              type="button"
              class="join-item btn btn-sm btn-ghost px-2"
              :disabled="page >= totalPages"
              aria-label="Last page"
              @click="setPage(totalPages)"
          >
            <ChevronDoubleRightIcon class="h-4 w-4" />
          </button>
        </div>

        <!-- Go to -->
        <div class="join">
          <span class="join-item flex items-center px-3 text-xs uppercase tracking-wider text-base-content/60 select-none">
            {{ t('table.goto') }}
          </span>
          <input
              v-model.number="gotoPage"
              type="number"
              :min="1"
              :max="Math.max(1, totalPages)"
              class="join-item input input-sm input-ghost focus:!outline-none w-16 text-center font-mono"
              @keyup.enter="applyGotoPage"
          />
          <button type="button" class="join-item btn btn-sm btn-primary" @click="applyGotoPage">{{ t('table.go') }}</button>
        </div>
        </template>
      </div>
    </div>

    <dialog :open="previewOpen" class="modal filters-modal">
      <div class="modal-box w-fit max-w-4xl h-auto !max-h-none overflow-visible p-4 sm:p-6">
        <h3 class="font-bold text-lg mb-3">{{ t('mediaFiles.preview') }}</h3>
        <div v-if="previewGallery.length > 1" class="flex items-center justify-between mb-3">
          <button type="button" class="btn btn-sm" :disabled="previewIndex <= 0" @click="prevPreview">‹</button>
          <span class="text-sm opacity-70">{{ previewIndex + 1 }} / {{ previewGallery.length }}</span>
          <button type="button" class="btn btn-sm" :disabled="previewIndex >= previewGallery.length - 1" @click="nextPreview">›</button>
        </div>
        <div v-if="previewUrl">
          <img
            v-if="previewKind === 'image'"
            :src="previewUrl"
            alt="preview"
            class="max-w-full max-h-[70vh] rounded mx-auto"
          />
          <video
            v-else-if="previewKind === 'video'"
            :src="previewUrl"
            controls
            autoplay
            class="max-w-full max-h-[70vh] rounded bg-black mx-auto"
          />
          <audio
            v-else-if="previewKind === 'audio'"
            :src="previewUrl"
            controls
            autoplay
            class="w-full"
          />
          <a v-else :href="previewUrl" target="_blank" class="link link-primary">
            {{ t('mediaFiles.openFile') }}
          </a>
        </div>
        <div v-if="previewGallery.length > 1" class="carousel rounded-box gap-2 mt-4">
          <div v-for="(media, idx) in previewGallery" :key="`${idx}-${mediaUrlFrom(media)}`" class="carousel-item">
            <button
              type="button"
              class="w-20 h-14 rounded border overflow-hidden bg-base-200"
              :class="idx === previewIndex ? 'border-primary' : 'border-base-300'"
              @click="setPreviewByIndex(idx)"
            >
              <img
                v-if="mediaKindFrom(media) === 'image' && mediaUrlFrom(media)"
                :src="mediaUrlFrom(media)"
                alt="thumb"
                class="w-full h-full object-cover"
              />
              <video
                v-else-if="mediaKindFrom(media) === 'video' && mediaUrlFrom(media)"
                :src="mediaUrlFrom(media)"
                preload="metadata"
                class="w-full h-full object-cover bg-black"
              />
              <div v-else class="w-full h-full flex items-center justify-center text-xs opacity-70">media</div>
            </button>
          </div>
        </div>
        <div class="modal-action">
          <button type="button" class="btn" @click="previewOpen = false">{{ t('common.cancel') }}</button>
        </div>
      </div>
      <form method="dialog" class="modal-backdrop">
        <button type="submit" @click="previewOpen = false">close</button>
      </form>
    </dialog>

    <!-- Floating actions menu (rendered into body to escape table overflow) -->
    <Teleport to="body">
      <transition
        enter-active-class="transition duration-150 ease-out"
        leave-active-class="transition duration-100 ease-in"
        enter-from-class="opacity-0 scale-95 -translate-y-1"
        enter-to-class="opacity-100 scale-100 translate-y-0"
        leave-from-class="opacity-100 scale-100 translate-y-0"
        leave-to-class="opacity-0 scale-95 -translate-y-1"
      >
        <div
          v-if="actionsOpen && actionsCurrentItem && actions?.length"
          ref="actionsPopupEl"
          class="menu-sheet fixed z-[200] min-w-[12rem] origin-top-right p-1.5 outline-none"
          :style="actionsStyle"
          role="menu"
          @click.stop
        >
          <button
            v-for="action in visibleActions(actionsCurrentItem)"
            :key="actionKey(action)"
            type="button"
            class="dt-menu-item"
            :class="{ 'dt-menu-item--danger': isDestructiveActionClass(actionClass(action, actionsCurrentItem)) }"
            role="menuitem"
            @click="onActionClick(action)"
          >
            {{ actionText(action, actionsCurrentItem) }}
          </button>
        </div>
      </transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import {computed, nextTick, onBeforeUnmount, onMounted, ref, useSlots, watch, type Component} from 'vue'
import {useMediaQuery} from '@vueuse/core'
import type {AxiosInstance} from 'axios'
import {resolveMedia as resolveCdnMedia} from '@/api/preview'

type T = any

export interface Column {
  key: string
  class?: string
  header: string
  headerClass?: string
  type?: 'default' | 'mediafile'
  /** false — не показывать клиентскую сортировку (например медиа). По умолчанию: mediafile выключено, иначе включено. */
  sortable?: boolean
  mediaResolver?: (item: T) => Record<string, any> | Array<Record<string, any>> | null
}

export interface Action<T = Record<string, any>> {
  id?: string
  label: string | ((item: T) => string)
  handler: (item: T) => void
  class?: string | ((item: T) => string)
  show?: (item: T) => boolean
  icon?: Component | ((item: T) => Component | null)
}

export interface FilterConfig {
  key: string
  label?: string
  type: 'text' | 'select' | 'multiselect' | 'date' | 'sort'
  placeholder?: string
  options?: { value: string; title: string }[]
  url?: string
  client?: AxiosInstance
  /** Серверный поиск: query-параметр (например `name` у `/os/items`). Без него select не даёт вводить текст. */
  searchParam?: string
  defaultValue?: string | Record<string, string> | unknown[]
  /** Обязательный фильтр (всегда включён, нельзя снять чекбоксом) */
  required?: boolean
  disableAll?: boolean
  loading?: boolean
  loadedOptions?: { value: string; title: string }[]
  /** Для type='date' — исторически «с временем»; сейчас в модалке всегда только календарь дат, в запрос уходит YYYY-MM-DD. */
  withTime?: boolean
  /** Минимальная дата в календаре (или фабрика — чтобы не устаревала overnight). */
  minDate?: Date | (() => Date)
  /** Максимальная дата в календаре. */
  maxDate?: Date | (() => Date)
  /** Опциональная группа фильтра в модалке. Если не указана — попадёт в общую секцию. */
  group?: string
  /** Опциональный человекочитаемый заголовок группы (если у первого фильтра группы — будет показан). */
  groupLabel?: string
  /** Для multiselect: максимум выбранных опций (vue-multiselect `max`). */
  multiselectMax?: number
  /** Для type='sort': поле строки, по которому упорядочивать локальный список. */
  sortKey?: string
  /**
   * Если задано, значение фильтра не уходит в query как `key=...`, а раскладывается
   * в несколько параметров (например одно поле группировки → time_bucket + group_dims).
   */
  expandToQueryParams?: (value: unknown) => Record<string, string | undefined>
  /** Вызывается при «Сохранить» в модалке фильтров для multiselect перед записью в localFilters. */
  normalizeMultiselectValue?: (value: unknown) => unknown
  /** Скрыть пункт списка (группировка). */
  optionHidden?: (
    opt: { value: string; title: string },
    selected: unknown,
    draft: Record<string, unknown>,
  ) => boolean
  /** Скрыть весь фильтр при несовместимом наборе в черновике. */
  filterHidden?: (draft: Record<string, unknown>) => boolean
}

import Multiselect from 'vue-multiselect'
import {VueDatePicker} from '@vuepic/vue-datepicker'
import {isDark} from '@/theme'
import {
  FunnelIcon,
  ViewColumnsIcon,
  XMarkIcon,
  ArrowPathIcon,
  InboxIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronDoubleLeftIcon,
  ChevronDoubleRightIcon,
  EllipsisHorizontalIcon,
  ArrowsUpDownIcon,
  ChevronUpIcon,
  ChevronDownIcon,
} from '@heroicons/vue/24/outline'

/** Стабильные ссылки: инлайн-объекты в шаблоне пересоздаются каждый render → VueDatePicker заново гоняет тяжёлую инициализацию. */
const modalDatePickerTimeConfig = Object.freeze({ enableTimePicker: false })
const modalDatePickerFormats = Object.freeze({ preview: 'dd.MM.yyyy' })

function resolveFilterDateBound(bound?: Date | (() => Date)): Date | undefined {
  if (!bound) return undefined
  return typeof bound === 'function' ? bound() : bound
}
const TEXT: Record<string, string> = {
  'table.limit': 'Лимит',
  'table.selectPlaceholder': 'Выберите...',
  'table.noResult': 'Ничего не найдено',
  'table.none': 'Без авто',
  'table.pageOf': 'Страница {page} из {total}',
  'table.shownOf': 'Показано {shown} из {total}',
  'table.pagingPages': 'Страницы',
  'table.pagingMore': 'Дозагрузка',
  'table.loadMore': 'Загрузить ещё',
  'table.loadingMore': 'Догружаем…',
  'table.activeFilters': 'Активные фильтры',
  'table.filters': 'Фильтры',
  'table.columns': 'Колонки',
  'table.resetFilters': 'Сбросить фильтры',
  'table.resetFiltersShort': 'Сброс',
  'table.chooseFilters': 'Выберите фильтры для таблицы',
  'table.chooseFiltersHint': 'Отметьте чекбоксами, какие фильтры показывать и применять к данным. Обязательные фильтры всегда включены.',
  'table.required': 'обязательный',
  'table.chooseColumns': 'Выберите колонки',
  'table.chooseColumnsHint': 'Отметьте, какие колонки отображать в таблице.',
  'table.refresh': 'Обновить',
  'table.autoRefresh': 'Авто-обновление',
  'table.sortColumn': 'Сортировка по колонке',
  'table.toggleSubrow': 'Развернуть',
  'table.loading': 'Загрузка…',
  'table.retry': 'Повторить',
  'table.goto': 'Перейти',
  'table.go': 'Ок',
  'actions.title': 'Действия',
  'common.cancel': 'Отмена',
  'common.save': 'Сохранить',
}

function t(key: string, arg?: string | Record<string, unknown>): string {
  let text = TEXT[key] ?? (typeof arg === 'string' ? arg : key)
  if (arg && typeof arg === 'object') {
    for (const [name, value] of Object.entries(arg)) {
      text = text.split(`{${name}}`).join(String(value))
    }
  }
  return text
}

/** С `min-width: 768px` в модалке фильтров — два месяца (`multi-calendars`), иначе один. Раскладку трогать не нужно — дефолт библиотеки. */
const filterModalDateTwoMonths = useMediaQuery('(min-width: 768px)')

const props = withDefaults(defineProps<{
  client?: AxiosInstance
  dataUrl?: string
  columns: Column[]
  actions?: Action<T>[]
  rowKey?: string
  filtersConfig?: FilterConfig[]
  extraParams?: Record<string, string | number | undefined>
  rows?: T[]
  emptyText?: string
  rowClickable?: boolean
  disableAutoRefresh?: boolean
  fixedLimit?: number
  hidePagination?: boolean
  initialEnabledColumnKeys?: string[]
  /** Включает разворачиваемые "сабстроки": слева у каждой строки появляется
   *  кнопка-шеврон, по клику разворачивается дополнительная панель со слотом
   *  `subrow`. Можно держать несколько раскрытых строк одновременно. */
  subrowEnabled?: boolean
  /** Ленивый загрузчик данных для сабстроки. Вызывается один раз при первом
   *  раскрытии строки. Результат прокидывается в slot `subrow` как `data`. */
  loadSubrow?: (item: T) => Promise<unknown>
  /** Компактный режим без обёрток/тулбара/пагинации. Используется когда таблицу
   *  встраивают в другой блок (например, в сабстроку родительской таблицы).
   *  - не рендерится верхний бар (фильтры, лимит, авто-обновление, рефреш)
   *  - не рендерится пагинация
   *  - не рендерится колонка actions (даже если actions переданы)
   *  - убраны рамка/тень/скругление контейнера
   *  - меньшие паддинги ячеек (table-xs)
   *  - отключён drag-and-drop колонок
   */
  lite?: boolean
  /** Выбор строк для графика: чекбоксы, лимит и дефолт первых N ключей `rowKey`. */
  seriesSelection?: { max: number; defaultCount: number } | null
  /**
   * Ключи `localFilters`: если значение любого из них изменилось с прошлого запроса данных,
   * перед загрузкой сбрасывается выбор строк графика (иначе merge offPage оставляет старые `group_key`).
   */
  seriesSelectionResetKeys?: string[]
  /**
   * Меняется при смене структуры group_key (биржа: время в ключе, шаг, измерения).
   * Тогда выбор серий графика сбрасывается на дефолт с текущей страницы, без merge старых ключей.
   */
  seriesGroupingSig?: string
  /** Рядом с пагинацией — режим дозагрузки следующих страниц при прокрутке. Для статы. */
  loadMore?: boolean
}>(), {
  filtersConfig: () => [],
  extraParams: () => ({}),
  loadMore: true,
  rowClickable: false,
})

const emit = defineEmits<{
  update: [{ items: T[]; total: number; appended?: boolean }]
  refresh: []
  'row-click': [T]
  'filters-changed': [Record<string, string>]
  'series-selection-change': [string[]]
}>()
const slots = useSlots()

const items = ref<T[]>([])
/** Сортировка только на фронте по текущей странице (без запроса к бэкенду) */
const clientSortKey = ref<string | null>(null)
const clientSortAsc = ref(true)
const total = ref(0)
const page = ref(1)
const limit = ref(25)
const loading = ref(false)
const localFilters = ref<Record<string, any>>({})
/** Копия фильтров внутри модалки; в запрос уходит только после «Сохранить». */
const modalDraftFilters = ref<Record<string, any>>({})
const filtersModalOpen = ref(false)
/** Временное состояние в модалке: какие фильтры отмечены чекбоксами */
const modalSelectedKeys = ref<string[]>([])
/** Какие фильтры включены для таблицы (после «Применить» в модалке) */
const enabledFilterKeys = ref<string[]>([])

/** Колонки (desktop): какие ключи сейчас включены */
const enabledColumnKeys = ref<string[]>([])
/** Временное состояние для модалки выбора колонок */
const modalColumnKeys = ref<string[]>([])
const columnsModalOpen = ref(false)
const previewOpen = ref(false)
const previewUrl = ref('')
const previewKind = ref<'image' | 'video' | 'audio' | 'other'>('other')
const previewGallery = ref<Array<Record<string, any>>>([])
const previewIndex = ref(0)
const draggingColumnKey = ref<string | null>(null)
const dragOverColumnKey = ref<string | null>(null)

// ===== Сабстроки (опциональная фича) =====
// expandedKeys — какие строки развернуты прямо сейчас.
// subrowState — кэш «загруженных данных»: чтобы повторное раскрытие
// не дёргало loadSubrow заново.
interface SubrowEntry {
  loading: boolean
  error: string | null
  data: unknown
}
const expandedKeys = ref<Set<string>>(new Set())
const subrowState = ref<Map<string, SubrowEntry>>(new Map())

// item: any — нарочно: Vue в `v-for` оборачивает T в UnwrapRefSimple<T>,
// поэтому строгая типизация только плодит TS2345-ошибки в шаблоне
// (как у соседних helper'ов вроде resolveValue/mediaCellKind).
const subrowKeyOf = (item: any): string => {
  const raw = props.rowKey ? item?.[props.rowKey as any] : item?.id
  if (raw === undefined || raw === null) return ''
  return String(raw)
}

const isSubrowExpanded = (item: any): boolean => {
  return expandedKeys.value.has(subrowKeyOf(item))
}

const getSubrowEntry = (item: any): SubrowEntry => {
  return subrowState.value.get(subrowKeyOf(item)) ?? { loading: false, error: null, data: null }
}

const runLoadSubrow = async (item: any) => {
  const key = subrowKeyOf(item)
  if (!key || !props.loadSubrow) return
  const next = new Map(subrowState.value)
  next.set(key, { loading: true, error: null, data: null })
  subrowState.value = next
  try {
    const data = await props.loadSubrow(item as T)
    const after = new Map(subrowState.value)
    after.set(key, { loading: false, error: null, data })
    subrowState.value = after
  } catch (e: unknown) {
    const err = e as { response?: { data?: { error?: string } }; message?: string }
    const message = err?.response?.data?.error ?? err?.message ?? 'load error'
    const after = new Map(subrowState.value)
    after.set(key, { loading: false, error: message, data: null })
    subrowState.value = after
  }
}

const toggleSubrow = (item: any) => {
  const key = subrowKeyOf(item)
  if (!key) return
  const next = new Set(expandedKeys.value)
  if (next.has(key)) {
    next.delete(key)
    expandedKeys.value = next
    return
  }
  next.add(key)
  expandedKeys.value = next
  if (props.loadSubrow && !subrowState.value.has(key)) {
    void runLoadSubrow(item)
  }
}

const reloadSubrow = (item: any) => {
  const key = subrowKeyOf(item)
  if (!key) return
  // Сбросим кэш и запросим заново. expandedKeys не трогаем — строка остаётся раскрытой.
  const after = new Map(subrowState.value)
  after.delete(key)
  subrowState.value = after
  void runLoadSubrow(item)
}

const collapseAllSubrows = () => {
  expandedKeys.value = new Set()
}

const showSeriesSelection = computed(
  () => Boolean(props.seriesSelection && props.rowKey && !props.lite),
)

const subrowColspan = computed(() => {
  const actionsCount = props.actions?.length && !props.lite ? 1 : 0
  const series = showSeriesSelection.value ? 1 : 0
  return visibleColumns.value.length + actionsCount + 1 + series
})

const selectedSeriesKeys = ref<string[]>([])
/** Снимок seriesSelectionResetKeys — сброс выбора при смене группировки (в т.ч. до merge offPage в sync). */
const lastSeriesSelectionFilterSig = ref('')
/** Снимок `seriesGroupingSig` — при смене не мёржим старые group_key с новой таблицей. */
const lastSeriesGroupingSigForChart = ref<string | null>(null)

function stableFilterShardForReset(v: unknown): string {
  if (v == null) return ''
  if (Array.isArray(v)) {
    const tokens: string[] = []
    for (const el of v) {
      if (el && typeof el === 'object' && 'value' in (el as object)) {
        tokens.push(String((el as { value: string }).value ?? '').trim().toLowerCase())
      } else {
        tokens.push(String(el ?? '').trim().toLowerCase())
      }
    }
    tokens.sort()
    return tokens.join('\u0001')
  }
  if (typeof v === 'object' && v !== null && 'value' in v) {
    return String((v as { value: string }).value ?? '').trim().toLowerCase()
  }
  return String(v).trim().toLowerCase()
}

function seriesSelectionResetSignature(): string {
  const keys = props.seriesSelectionResetKeys
  if (!keys?.length) return ''
  return keys.map((k) => `${k}=${stableFilterShardForReset(localFilters.value[k])}`).join('|')
}

function sameSeriesKeysOrder(a: readonly string[], b: readonly string[]): boolean {
  if (a.length !== b.length) return false
  for (let i = 0; i < a.length; i++) if (a[i] !== b[i]) return false
  return true
}

function rowSeriesSelectionKey(item: T): string {
  const rk = props.rowKey
  if (!rk) return ''
  const v = (item as Record<string, unknown>)[rk as string]
  if (v === undefined || v === null) return ''
  return String(v)
}

/** Сохраняем выбор при обновлении строк; дефолт только если ещё ничего не выбрано. */
function syncSeriesSelectionWithItems() {
  const cfg = props.seriesSelection
  if (!cfg || !props.rowKey || !showSeriesSelection.value) {
    return
  }
  const gSig = props.seriesGroupingSig
  if (typeof gSig === 'string' && gSig.length > 0) {
    if (lastSeriesGroupingSigForChart.value === null) {
      lastSeriesGroupingSigForChart.value = gSig
    } else if (lastSeriesGroupingSigForChart.value !== gSig) {
      lastSeriesGroupingSigForChart.value = gSig
      const keysOnPageEarly = items.value.map((it) => rowSeriesSelectionKey(it)).filter(Boolean)
      if (keysOnPageEarly.length === 0) {
        if (selectedSeriesKeys.value.length > 0) {
          selectedSeriesKeys.value = []
          emit('series-selection-change', [])
        }
        return
      }
      const takeEarly = Math.min(cfg.defaultCount, cfg.max, keysOnPageEarly.length)
      const nextEarly = keysOnPageEarly.slice(0, Math.max(takeEarly, 0))
      selectedSeriesKeys.value = nextEarly
      emit('series-selection-change', [...nextEarly])
      return
    }
  }
  const keysOnPage = items.value.map((it) => rowSeriesSelectionKey(it)).filter(Boolean)
  const onPage = new Set(keysOnPage)
  const prev = selectedSeriesKeys.value

  if (keysOnPage.length === 0) {
    if (prev.length > 0) {
      selectedSeriesKeys.value = []
      emit('series-selection-change', [])
    }
    return
  }

  if (prev.length === 0) {
    const take = Math.min(cfg.defaultCount, cfg.max, keysOnPage.length)
    const next = keysOnPage.slice(0, Math.max(take, 0))
    selectedSeriesKeys.value = next
    emit('series-selection-change', [...next])
    return
  }

  const keptOnPage = prev.filter((k) => onPage.has(k))
  const offPage = prev.filter((k) => !onPage.has(k))
  const mergedUnique: string[] = []
  for (const k of [...offPage, ...keptOnPage]) {
    if (mergedUnique.includes(k)) continue
    mergedUnique.push(k)
    if (mergedUnique.length >= cfg.max) break
  }

  let next: string[]
  if (mergedUnique.length > 0) {
    next = mergedUnique
  } else {
    const take = Math.min(cfg.defaultCount, cfg.max, keysOnPage.length)
    next = keysOnPage.slice(0, Math.max(take, 0))
  }
  if (sameSeriesKeysOrder(prev, next)) return
  selectedSeriesKeys.value = next
  emit('series-selection-change', [...next])
}

function isSeriesKeyChecked(item: T): boolean {
  const k = rowSeriesSelectionKey(item)
  return k !== '' && selectedSeriesKeys.value.includes(k)
}

function onSeriesCheckboxChange(item: T, checked: boolean) {
  const cfg = props.seriesSelection
  if (!cfg || !props.rowKey) return
  const k = rowSeriesSelectionKey(item)
  if (!k) return
  const max = cfg.max
  let next = [...selectedSeriesKeys.value]
  if (checked) {
    if (next.includes(k)) return
    if (next.length >= max) return
    next.push(k)
  } else {
    next = next.filter((x) => x !== k)
  }
  selectedSeriesKeys.value = next
  emit('series-selection-change', next)
}

/** Сброс выбора строк для графика (родитель при смене фильтров / группировки). */
function clearSeriesSelection() {
  if (selectedSeriesKeys.value.length > 0) {
    selectedSeriesKeys.value = []
  }
  emit('series-selection-change', [])
}

watch(
  () => items.value,
  () => {
    syncSeriesSelectionWithItems()
  },
)

watch(
  () => props.seriesSelection,
  (cfg, prevCfg) => {
    if (!cfg) {
      selectedSeriesKeys.value = []
      emit('series-selection-change', [])
      return
    }
    // Смена лимита/режима (10 vs безлимит): не вызывать sync сразу — иначе при старых items
    // подберутся group_key прежнего формата; дождёмся watch(items) после fetch.
    if (prevCfg != null && prevCfg !== cfg) {
      selectedSeriesKeys.value = []
      emit('series-selection-change', [])
      return
    }
    syncSeriesSelectionWithItems()
  },
)

const columnsByKey = computed(() => new Map(props.columns.map(col => [col.key, col] as const)))
const visibleColumns = computed(() =>
  enabledColumnKeys.value
    .map(key => columnsByKey.value.get(key))
    .filter((col): col is Column => Boolean(col))
)

const totalPages = computed(() => Math.ceil(total.value / limit.value))
const hasNextPage = computed(() => page.value < totalPages.value && items.value.length > 0)

const gotoPage = ref(1)
const pageSelect = ref(1)

function buildPageTokens(totalP: number, current: number, radius: number, includeEdges: boolean): string[] {
  const start = Math.max(1, current - radius)
  const end = Math.min(totalP, current + radius)

  const pages: number[] = []
  if (includeEdges) pages.push(1)
  for (let p = start; p <= end; p++) pages.push(p)
  if (includeEdges) pages.push(totalP)

  const uniqPages = Array.from(new Set(pages)).sort((a, b) => a - b)
  if (!uniqPages.length) return ['1']

  const tokens: Array<number | '…'> = []
  for (let i = 0; i < uniqPages.length; i++) {
    const p = uniqPages[i]
    const prev = uniqPages[i - 1]
    if (i > 0 && prev != null && p - prev > 1) tokens.push('…')
    tokens.push(p)
  }
  return tokens.map(String)
}

const pageTokensDesktop = computed(() => {
  const totalP = Math.max(1, totalPages.value || 1)
  const current = Math.min(Math.max(1, page.value), totalP)
  // 2 prev + current + 2 next, plus first/last
  return buildPageTokens(totalP, current, 2, true)
})

const pageTokensMobile = computed(() => {
  const totalP = Math.max(1, totalPages.value || 1)
  const current = Math.min(Math.max(1, page.value), totalP)
  // tighter for phones: 1 prev + current + 1 next, no edges (prevents overflow)
  return buildPageTokens(totalP, current, 1, false)
})

const pagerNarrow = useMediaQuery('(max-width: 639px)')
const pageTokens = computed(() => (pagerNarrow.value ? pageTokensMobile.value : pageTokensDesktop.value))

function isFilterRequired(filter: FilterConfig): boolean {
  return filter.required === true
}

/** Ключи обязательных фильтров (всегда включены) */
const requiredFilterKeys = computed(() =>
  (props.filtersConfig ?? []).filter(f => isFilterRequired(f)).map(f => f.key)
)

/** Только те фильтры, которые пользователь включил через модалку */
const activeFiltersConfig = computed(() =>
  (props.filtersConfig ?? []).filter(f => enabledFilterKeys.value.includes(f.key))
)

function sortDirection(filter: FilterConfig, value: unknown): string {
  const picked = selectValueOf(value)
  if (picked === 'asc' || picked === 'desc') return picked
  const fallback = selectValueOf(filter.defaultValue)
  return fallback === 'asc' ? 'asc' : 'desc'
}

function sortFilterIsCustom(filter: FilterConfig): boolean {
  return sortDirection(filter, localFilters.value[filter.key]) !== sortDirection(filter, filter.defaultValue)
}

/** Узкие фильтры. Сортировка «сначала новые» в счётчик не входит: это порядок по умолчанию. */
const narrowingFilterCount = computed(() =>
  activeFiltersConfig.value.filter((filter) => filter.type !== 'sort' || sortFilterIsCustom(filter)).length,
)

function formatActiveFilterValue(value: unknown): string {
  if (value == null || value === '') return ''
  if (value instanceof Date) return formatDateYmdLocal(value)
  if (Array.isArray(value)) {
    return value.map((item) => formatActiveFilterValue(item)).filter(Boolean).join(', ')
  }
  if (typeof value === 'object') {
    const row = value as { title?: unknown; value?: unknown }
    if (row.value == null || row.value === '') return ''
    const title = row.title != null && String(row.title).trim() !== '' ? String(row.title) : String(row.value)
    return title
  }
  return String(value)
}

/** Тихая строка над таблицей: только то, что реально уходит в запрос. */
const activeFilterChips = computed(() => {
  const chips: { key: string; label: string; value: string }[] = []
  for (const filter of activeFiltersConfig.value) {
    if (filter.filterHidden?.(localFilters.value as Record<string, unknown>)) continue
    const value = formatActiveFilterValue(localFilters.value[filter.key])
    if (!value) continue
    chips.push({ key: filter.key, label: filter.label || filter.key, value })
  }
  return chips
})

function selectValueOf(v: unknown): string {
  if (v && typeof v === 'object' && !Array.isArray(v) && 'value' in v) {
    return String((v as { value?: string }).value ?? '')
  }
  return typeof v === 'string' ? v : ''
}

function resolvedFilterDefault(filter: FilterConfig): unknown {
  if (filter.type === 'multiselect') return filter.defaultValue ?? []
  if (filter.type === 'date') {
    const dv = filter.defaultValue
    return Array.isArray(dv) ? dv : dv != null && dv !== '' ? dv : []
  }
  return filter.defaultValue ?? ''
}

function filterDefaultApplies(filter: FilterConfig): boolean {
  const v = resolvedFilterDefault(filter)
  if (v === '' || v === null || v === undefined) return false
  if (Array.isArray(v) && v.length === 0) return false
  if (typeof v === 'object' && !Array.isArray(v) && 'value' in v && !selectValueOf(v)) return false
  return true
}

function initEnabledFilterKeys() {
  const required = requiredFilterKeys.value
  const withDefault = (props.filtersConfig ?? [])
    .filter(f => !isFilterRequired(f) && filterDefaultApplies(f))
    .map(f => f.key)
  enabledFilterKeys.value = [...new Set([...required, ...withDefault])]
}

function hydrateSelectFilterValues(state: Record<string, any>): Record<string, any> {
  const out = cloneFiltersState(state)
  for (const f of props.filtersConfig ?? []) {
    if (f.type !== 'select' && f.type !== 'sort') continue
    const val = selectValueOf(out[f.key])
    if (!val) continue
    const opt = translatedOptions(f).find(o => o.value === val)
    if (opt) out[f.key] = opt
  }
  return out
}

// Инициализация дефолтных фильтров
const initFilters = () => {
  if (!props.filtersConfig) return
  const defaults: Record<string, any> = {}
  for (const filter of props.filtersConfig) {
    defaults[filter.key] = resolvedFilterDefault(filter)
  }
  localFilters.value = defaults
}

/** Range VueDatePicker ждёт массив (в т.ч. пустой), а не '' — иначе тяжёлая поломка/фриз при mount. */
function normalizeDateFilterDraft(state: Record<string, any>): Record<string, any> {
  const out = cloneFiltersState(state)
  for (const f of props.filtersConfig ?? []) {
    if (f.type !== 'date') continue
    const v = out[f.key]
    if (v === '' || v === null || v === undefined || !Array.isArray(v)) out[f.key] = []
  }
  return out
}

function cloneFiltersState(src: Record<string, any>): Record<string, any> {
  try {
    return structuredClone(src) as Record<string, any>
  } catch {
    const out: Record<string, any> = { ...src }
    for (const k of Object.keys(out)) {
      const v = out[k]
      if (v instanceof Date) {
        out[k] = new Date(v.getTime())
      } else if (Array.isArray(v)) {
        out[k] = v.map((item) =>
          item instanceof Date
            ? new Date(item.getTime())
            : item && typeof item === 'object'
              ? { ...item }
              : item
        )
      } else if (v && typeof v === 'object') {
        out[k] = { ...v }
      }
    }
    return out
  }
}


/**
 * Сериализует текущее состояние фильтров в URLSearchParams в том же формате,
 * в котором их отправляет основной fetchData. Используется внешним кодом
 * (например, родителем через ref/defineExpose) для построения совместимых
 * подзапросов (например, "детали по строке"), чтобы не дублировать логику.
 *
 * @param overrides - дополнительные параметры запроса, перезаписывающие фильтры.
 *                    Можно передать null/undefined для удаления (например, page/limit).
 */
function filterConfigByKey(key: string): FilterConfig | undefined {
  return props.filtersConfig?.find(f => f.key === key)
}

/** Календарная YYYY-MM-DD в локальной TZ (не UTC через toISOString — иначе «16» уезжает в «15»). */
function formatDateYmdLocal(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function serializeFilterEntry(_k: string, v: unknown): string {
  if (Array.isArray(v)) {
    return v
      .map(opt => {
        if (typeof opt === 'object' && opt !== null) {
          if (opt instanceof Date) {
            return formatDateYmdLocal(opt)
          }
          return (opt as { value?: string }).value ?? ''
        }
        return opt
      })
      .join(',')
  }
  if (typeof v === 'object' && v !== null && 'value' in v) {
    return String((v as { value: string }).value ?? '')
  }
  return String(v ?? '')
}

const buildFilterParams = (overrides?: Record<string, string | null | undefined>): URLSearchParams => {
  const params = new URLSearchParams({
    page: page.value.toString(),
    limit: limit.value.toString(),
  })

  const active = enabledFilterKeys.value
  for (const [k, v] of Object.entries(localFilters.value)) {
    if (active.length > 0 && !active.includes(k)) continue
    if (v === '' || v === null || v === undefined) continue
    if (Array.isArray(v) && v.length === 0) continue

    const filter = filterConfigByKey(k)
    if (filter?.filterHidden?.(localFilters.value as Record<string, unknown>)) continue
    if (filter?.expandToQueryParams) {
      const expanded = filter.expandToQueryParams(v)
      for (const [qk, qv] of Object.entries(expanded)) {
        if (qv === null || qv === undefined || qv === '') params.delete(qk)
        else params.set(qk, qv)
      }
      continue
    }

    if (filter?.type === 'date' && Array.isArray(v)) {
      const dates = v.filter((item): item is Date => item instanceof Date)
      if (dates[0]) params.set('from', formatDateYmdLocal(dates[0]))
      if (dates[1] || dates[0]) params.set('to', formatDateYmdLocal(dates[1] || dates[0]))
      continue
    }

    params.set(k, serializeFilterEntry(k, v))
  }

  for (const [k, v] of Object.entries(props.extraParams || {})) {
    if (v == null || v === '') continue
    params.set(k, String(v))
  }

  if (overrides) {
    for (const [k, v] of Object.entries(overrides)) {
      if (v === null || v === undefined) params.delete(k)
      else params.set(k, v)
    }
  }
  return params
}

const loadMoreEnabled = computed(() => props.loadMore !== false)
const isLocal = computed(() => props.rows !== undefined)
const pagingMode = ref<'pages' | 'more'>('pages')
const loadingMore = ref(false)

function activeListSort(): { key: string; asc: boolean } | null {
  for (const filter of props.filtersConfig || []) {
    if (filter.type !== 'sort') continue
    if (!enabledFilterKeys.value.includes(filter.key) && !filter.required) continue
    return {
      key: filter.sortKey || 'created_at',
      asc: sortDirection(filter, localFilters.value[filter.key]) === 'asc',
    }
  }
  return null
}

function timeOf(item: T, key: string): number {
  const raw = (item as Record<string, unknown>)?.[key]
  const parsed = raw instanceof Date ? raw.getTime() : Date.parse(String(raw ?? ''))
  return Number.isFinite(parsed) ? parsed : Number.POSITIVE_INFINITY
}

function compareSorted(a: T, b: T, sort: { key: string; asc: boolean }): number {
  const left = timeOf(a, sort.key)
  const right = timeOf(b, sort.key)
  if (left !== right) return sort.asc ? left - right : right - left
  const ida = String((a as { id?: string }).id ?? '')
  const idb = String((b as { id?: string }).id ?? '')
  return idb.localeCompare(ida)
}

function syncLocal() {
  const filtered = (props.rows || []).filter((item) => {
    for (const f of props.filtersConfig || []) {
      if (f.type === 'sort') continue
      if (!enabledFilterKeys.value.includes(f.key) && !f.required) continue
      const v = localFilters.value[f.key]
      if (v == null || v === '' || (Array.isArray(v) && v.length === 0)) continue
      const raw = String((item as Record<string, unknown>)?.[f.key] ?? '')
      if (f.type === 'text') {
        if (!raw.toLowerCase().includes(String(v).toLowerCase())) return false
      } else if (f.type === 'select' || f.type === 'multiselect') {
        const wanted = (Array.isArray(v) ? v : [v])
          .map((x) => (x && typeof x === 'object' && 'value' in x ? String((x as { value?: unknown }).value ?? '') : String(x)))
          .filter(Boolean)
        if (wanted.length && !wanted.includes(raw)) return false
      }
    }
    return true
  })
  const sort = activeListSort()
  if (sort) filtered.sort((a, b) => compareSorted(a, b, sort))
  total.value = filtered.length
  const size = limit.value || 1
  if (pagingMode.value === 'more') {
    items.value = filtered.slice(0, page.value * size) as T[]
  } else {
    const start = (page.value - 1) * size
    items.value = filtered.slice(start, start + size) as T[]
  }
}

let fetchGen = 0
const fetchData = async (opts?: { append?: boolean }) => {
  const append = opts?.append === true && pagingMode.value === 'more'
  const gen = ++fetchGen
  const resetSig = seriesSelectionResetSignature()
  if (resetSig !== '') {
    if (
      lastSeriesSelectionFilterSig.value !== '' &&
      resetSig !== lastSeriesSelectionFilterSig.value &&
      props.seriesSelection
    ) {
      selectedSeriesKeys.value = []
      emit('series-selection-change', [])
    }
    lastSeriesSelectionFilterSig.value = resetSig
  }

  if (isLocal.value) {
    syncLocal()
    emit('update', { items: items.value, total: total.value, appended: append })
    return true
  }
  if (!props.client || !props.dataUrl) return false

  if (append) loadingMore.value = true
  else loading.value = true
  try {
    const params = buildFilterParams()
    const { data } = await props.client.get(`${props.dataUrl}?${params}`)
    // Медленный предыдущий запрос не должен затирать уже показанные строки.
    if (gen !== fetchGen) return false
    const raw = Array.isArray(data?.items) ? data.items : Array.isArray(data?.lists) ? data.lists : Array.isArray(data) ? data : []
    const list = raw
    items.value = append ? [...items.value, ...list] : list
    total.value = Array.isArray(data) ? (append ? items.value.length : list.length) : (data?.total ?? list.length)
    // Когда меняется набор строк (пагинация/фильтры/refresh) —
    // сбрасываем состояние сабстрок, чтобы старые данные не «приклеивались»
    // к новым строкам с теми же rowKey. Дозагрузка строки не подменяет.
    if (props.subrowEnabled && !append) {
      expandedKeys.value = new Set()
      subrowState.value = new Map()
    }
    emit('update', { items: items.value, total: total.value, appended: append })
    return true
  } catch {
    if (append && gen === fetchGen) page.value = Math.max(1, page.value - 1)
    // Toast уже показал axios interceptor. Не роняем Uncaught (in promise)
    // на fire-and-forget вызовах (pagination / auto-refresh / watch limit).
    return false
  } finally {
    if (gen === fetchGen) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

const translatedOptions = (filter: FilterConfig) => {
  const opts = selectOptions(filter)
  if (!opts.length) return []

  const selected = filtersModalOpen.value
    ? modalDraftFilters.value[filter.key]
    : localFilters.value[filter.key]

  return opts
    .filter((opt) => !filter.optionHidden?.(opt, selected, currentFilterDraft()))
    .map((opt) => ({
      ...opt,
      title: t(`${opt.title}`),
    }))
}

type SelectOption = { value: string; title: string }

/**
 * Опции с url живут здесь, а не на объектах filtersConfig.
 * Родитель часто отдаёт computed и пересоздаёт объекты (локаль, справочник форматов) —
 * запись loadedOptions в них терялась, и списки демандов/эндпоинтов оставались пустыми до перезагрузки.
 */
const dynamicOptions = ref<Record<string, SelectOption[]>>({})
const optionsLoading = ref<Record<string, boolean>>({})
const optionsSearching = ref<Record<string, boolean>>({})
const optionsLoaded = ref<Record<string, boolean>>({})
const optionReqGen: Record<string, number> = {}
const optionSearchTimers: Record<string, number> = {}
const optionSearchQuery: Record<string, string> = {}

function extractOptionItems(data: unknown): SelectOption[] {
  const raw = Array.isArray(data)
    ? data
    : data && typeof data === 'object' && Array.isArray((data as { items?: unknown }).items)
      ? (data as { items: unknown[] }).items
      : []
  const out: SelectOption[] = []
  for (const item of raw) {
    if (!item || typeof item !== 'object') continue
    const row = item as { value?: unknown; title?: unknown }
    if (row.value == null || row.value === '') continue
    out.push({ value: String(row.value), title: String(row.title ?? row.value) })
  }
  return out
}

function selectedFilterOptions(filter: FilterConfig): SelectOption[] {
  const raw = (filtersModalOpen.value ? modalDraftFilters.value : localFilters.value)[filter.key]
  const list = Array.isArray(raw) ? raw : raw ? [raw] : []
  const out: SelectOption[] = []
  for (const item of list) {
    if (!item || typeof item !== 'object' || !('value' in item)) continue
    const value = String((item as { value?: unknown }).value ?? '')
    if (!value) continue
    const title = String((item as { title?: unknown }).title ?? value)
    out.push({ value, title })
  }
  return out
}

function mergeWithSelected(filter: FilterConfig, items: SelectOption[]): SelectOption[] {
  const byValue = new Map<string, SelectOption>()
  for (const opt of items) byValue.set(opt.value, opt)
  for (const opt of selectedFilterOptions(filter)) {
    if (!byValue.has(opt.value)) byValue.set(opt.value, opt)
  }
  return [...byValue.values()]
}

const isOptionsLoading = (filter: FilterConfig) => !!optionsLoading.value[filter.key]
const isOptionsSearching = (filter: FilterConfig) => !!optionsSearching.value[filter.key]

async function loadOneFilterOptions(filter: FilterConfig, query = '') {
  if (!filter.url) return
  const key = filter.key
  const gen = (optionReqGen[key] ?? 0) + 1
  optionReqGen[key] = gen
  const searching = query !== ''
  const blockInput = !searching && !(dynamicOptions.value[key]?.length)
  optionsLoading.value = { ...optionsLoading.value, [key]: blockInput }
  optionsSearching.value = { ...optionsSearching.value, [key]: searching }
  const client = filter.client ?? props.client
  if (!client) return
  try {
    const params = filter.searchParam && query ? { [filter.searchParam]: query } : undefined
    const { data } = await client.get(filter.url, { params })
    if (optionReqGen[key] !== gen) return
    optionSearchQuery[key] = query
    dynamicOptions.value = {
      ...dynamicOptions.value,
      [key]: mergeWithSelected(filter, extractOptionItems(data)),
    }
    if (!query) optionsLoaded.value = { ...optionsLoaded.value, [key]: true }
  } catch {
    // Интерцептор уже показал toast. Пустой кэш не затираем успешным ответом более раннего запроса.
  } finally {
    if (optionReqGen[key] === gen) {
      optionsLoading.value = { ...optionsLoading.value, [key]: false }
      optionsSearching.value = { ...optionsSearching.value, [key]: false }
    }
  }
}

const loadDynamicOptions = async () => {
  const filters = (props.filtersConfig ?? []).filter((filter) => filter.url)
  await Promise.all(filters.map((filter) => loadOneFilterOptions(filter)))
}

const dynamicOptionSignature = computed(() =>
  (props.filtersConfig ?? [])
    .filter((filter) => filter.url)
    .map((filter) => `${filter.key}\0${filter.url}\0${filter.searchParam ?? ''}`)
    .join('\n'),
)

watch(dynamicOptionSignature, (next, prev) => {
  if (!next || next === prev) return
  void loadDynamicOptions()
})

function onFilterSearch(filter: FilterConfig, query: string) {
  if (!filter.searchParam || !filter.url) return
  const q = query.trim()
  if (q === (optionSearchQuery[filter.key] ?? '')) return
  window.clearTimeout(optionSearchTimers[filter.key])
  optionSearchTimers[filter.key] = window.setTimeout(() => {
    void loadOneFilterOptions(filter, q)
  }, 250)
}

const selectOptions = (filter?: FilterConfig) => {
  if (!filter) return []
  if (filter.url) return dynamicOptions.value[filter.key] ?? filter.loadedOptions ?? []
  return filter.options ?? filter.loadedOptions ?? []
}

const resetFilters = async () => {
  initFilters()
  initEnabledFilterKeys()
  localFilters.value = hydrateSelectFilterValues(localFilters.value)
  page.value = 1
  // Сброс выбора серий здесь же: родитель может не успеть вызвать clearSeriesSelection через ref,
  // и тогда watch(items) смёржит старые group_key с новыми строками после fetch.
  clearSeriesSelection()
  // Сначала уведомляем родителя (сброс выбора строк графика и т.д.), затем подменяем items —
  // иначе watch(items) успеет смёржить старые group_key с новой страницей.
  emit('filters-changed', { ...localFilters.value })
  await fetchData()
}

/**
 * Группирует фильтры по `group`. Сохраняет порядок появления.
 * Возвращает массив { key, label, items } где `key` — id группы (или '' для не-сгруппированных).
 * Если ни у одного фильтра нет `group`, вернёт один безымянный блок.
 */
function currentFilterDraft(): Record<string, unknown> {
  return (filtersModalOpen.value ? modalDraftFilters.value : localFilters.value) as Record<string, unknown>
}

function filterIsHidden(filter: FilterConfig): boolean {
  return !!filter.filterHidden?.(currentFilterDraft())
}

function emptyFilterValue(filter: FilterConfig): unknown {
  if (filter.type === 'multiselect' || filter.type === 'date') return []
  if (filter.defaultValue !== undefined) return filter.defaultValue
  return ''
}

const groupedFilters = computed<{ key: string; label?: string; items: FilterConfig[] }[]>(() => {
  const order: string[] = []
  const groups: Record<string, { label?: string; items: FilterConfig[] }> = {}
  for (const f of props.filtersConfig ?? []) {
    if (filterIsHidden(f)) continue
    const gKey = f.group ?? ''
    if (!(gKey in groups)) {
      groups[gKey] = { label: f.groupLabel, items: [] }
      order.push(gKey)
    } else if (!groups[gKey].label && f.groupLabel) {
      groups[gKey].label = f.groupLabel
    }
    groups[gKey].items.push(f)
  }
  return order
    .filter((k) => groups[k].items.length > 0)
    .map((k) => ({ key: k, label: groups[k].label, items: groups[k].items }))
})

const hasGroupedFilters = computed(() => groupedFilters.value.some((g) => g.key !== ''))

/**
 * Состояние «свёрнуто» по ключу группы. По умолчанию все группы свёрнуты —
 * пользователь раскрывает только нужные.
 * Группа без `group` (key === '') всегда открыта (это «дефолтные» фильтры).
 */
const collapsedGroups = ref<Record<string, boolean>>({})

const isGroupCollapsed = (key: string) => {
  if (!key) return false
  return collapsedGroups.value[key] !== false
}

const toggleGroup = (key: string) => {
  if (!key) return
  collapsedGroups.value = {
    ...collapsedGroups.value,
    [key]: !isGroupCollapsed(key),
  }
}

const groupActiveCount = (group: { key: string; items: FilterConfig[] }) => {
  if (!group.key) return 0
  return group.items.reduce((acc, f) => {
    if (isFilterRequired(f)) return acc + 1
    return modalSelectedKeys.value.includes(f.key) ? acc + 1 : acc
  }, 0)
}

const openFiltersModal = () => {
  modalSelectedKeys.value = [...enabledFilterKeys.value]
  modalDraftFilters.value = normalizeDateFilterDraft(localFilters.value)
  filtersModalOpen.value = true
  const missing = (props.filtersConfig ?? []).some((filter) => filter.url && !optionsLoaded.value[filter.key])
  if (missing) void loadDynamicOptions()
}

const toggleFilterKey = (key: string, checked: boolean) => {
  const filter = props.filtersConfig?.find(f => f.key === key)
  if (filter && isFilterRequired(filter)) return
  if (checked) {
    if (!modalSelectedKeys.value.includes(key)) modalSelectedKeys.value = [...modalSelectedKeys.value, key]
    if (filter?.type === 'date') {
      const cur = modalDraftFilters.value[key]
      if (cur === '' || cur === null || cur === undefined || !Array.isArray(cur)) {
        modalDraftFilters.value = { ...modalDraftFilters.value, [key]: [] }
      }
    }
  } else {
    modalSelectedKeys.value = modalSelectedKeys.value.filter(k => k !== key)
  }
}

/** Клик по карточке фильтра (не по чекбоксу/лейблу и не по полям ввода) — включает/выключает фильтр */
function onOptionalFilterRowClick(filter: FilterConfig, e: MouseEvent) {
  if (isFilterRequired(filter)) return
  const raw = e.target
  if (!raw || !(raw instanceof Element)) return
  if (raw.closest('.filter-row-controls')) return
  if (raw.closest('label')) return
  if (raw.closest('button')) return
  if (raw.closest('a[href]')) return
  const on = modalSelectedKeys.value.includes(filter.key)
  toggleFilterKey(filter.key, !on)
}

const applyFiltersModal = async () => {
  let next = cloneFiltersState(modalDraftFilters.value)
  for (const f of props.filtersConfig ?? []) {
    if (f.type !== 'multiselect' || typeof f.normalizeMultiselectValue !== 'function') continue
    if (!(f.key in next)) continue
    next[f.key] = f.normalizeMultiselectValue(next[f.key])
  }
  let enabled = [...new Set([...requiredFilterKeys.value, ...modalSelectedKeys.value])]
  for (const f of props.filtersConfig ?? []) {
    if (!f.filterHidden?.(next as Record<string, unknown>)) continue
    next[f.key] = emptyFilterValue(f)
    enabled = enabled.filter((k) => k !== f.key)
  }
  enabledFilterKeys.value = enabled
  localFilters.value = next
  filtersModalOpen.value = false
  page.value = 1
  clearSeriesSelection()
  // Родитель сбрасывает выбор строк графика до смены items (см. syncSeriesSelectionWithItems + offPage).
  emit('filters-changed', { ...localFilters.value })
  await fetchData()
}

function coerceExternalFilterValue(filter: FilterConfig, value: unknown) {
  if (filter.type === 'select' && typeof value === 'string') {
    const opt = selectOptions(filter).find(o => o.value === value)
    return opt ?? { value, title: value }
  }
  if (filter.type === 'multiselect' && typeof value === 'string') {
    const opt = selectOptions(filter).find(o => o.value === value)
    return [opt ?? { value, title: value }]
  }
  return value
}

/** Applies filter values supplied by an embedded detail view and reloads the table. */
const applyExternalFilters = async (values: Record<string, unknown>) => {
  const allowed = new Set((props.filtersConfig ?? []).map(filter => filter.key))
  const next = cloneFiltersState(localFilters.value)
  const enabled = new Set([...requiredFilterKeys.value, ...enabledFilterKeys.value])
  for (const [key, value] of Object.entries(values)) {
    if (!allowed.has(key) || value === '' || value === null || value === undefined) continue
    const filter = filterConfigByKey(key)
    next[key] = filter ? coerceExternalFilterValue(filter, value) : value
    enabled.add(key)
  }
  localFilters.value = next
  enabledFilterKeys.value = [...enabled]
  page.value = 1
  clearSeriesSelection()
  emit('filters-changed', { ...localFilters.value })
  await fetchData()
}

const removeExternalFilter = async (key: string) => {
  const filter = filterConfigByKey(key)
  if (!filter || isFilterRequired(filter)) return
  const next = cloneFiltersState(localFilters.value)
  next[key] = filter.type === 'multiselect' || filter.type === 'date' ? [] : ''
  enabledFilterKeys.value = enabledFilterKeys.value.filter(k => k !== key)
  localFilters.value = next
  page.value = 1
  clearSeriesSelection()
  emit('filters-changed', { ...localFilters.value })
  await fetchData()
}

// --- выбор колонок (desktop)
const initColumnsVisibility = () => {
  if (!props.columns?.length) {
    enabledColumnKeys.value = []
    return
  }
  const allKeys = props.columns.map(c => c.key)
  if (!enabledColumnKeys.value.length) {
    const initial = (props.initialEnabledColumnKeys ?? []).filter((k, idx, arr) => arr.indexOf(k) === idx && allKeys.includes(k))
    enabledColumnKeys.value = initial.length ? initial : allKeys
  } else {
    const kept = enabledColumnKeys.value.filter(k => allKeys.includes(k))
    const missing = allKeys.filter(k => !kept.includes(k))
    enabledColumnKeys.value = [...kept, ...missing]
  }
}

const openColumnsModal = () => {
  if (!enabledColumnKeys.value.length) {
    initColumnsVisibility()
  }
  modalColumnKeys.value = [...enabledColumnKeys.value]
  columnsModalOpen.value = true
}

const toggleColumnKey = (key: string, checked: boolean) => {
  if (checked) {
    if (!modalColumnKeys.value.includes(key)) {
      modalColumnKeys.value = [...modalColumnKeys.value, key]
    }
  } else {
    // не даём выключить все колонки
    if (modalColumnKeys.value.length <= 1) return
    modalColumnKeys.value = modalColumnKeys.value.filter(k => k !== key)
  }
}

const applyColumnsModal = () => {
  if (!modalColumnKeys.value.length) return
  enabledColumnKeys.value = [...modalColumnKeys.value]
  columnsModalOpen.value = false
}

function moveColumnKey(fromKey: string, toKey: string) {
  if (fromKey === toKey) return
  const order = [...enabledColumnKeys.value]
  const fromIdx = order.indexOf(fromKey)
  const toIdx = order.indexOf(toKey)
  if (fromIdx === -1 || toIdx === -1) return
  const [moved] = order.splice(fromIdx, 1)
  order.splice(toIdx, 0, moved)
  enabledColumnKeys.value = order
}

function onHeaderDragStart(key: string, event: DragEvent) {
  draggingColumnKey.value = key
  event.dataTransfer?.setData('text/plain', key)
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
  }
}

function onHeaderDragOver(key: string, event: DragEvent) {
  if (!draggingColumnKey.value || draggingColumnKey.value === key) return
  dragOverColumnKey.value = key
  if (event.dataTransfer) {
    event.dataTransfer.dropEffect = 'move'
  }
}

function onHeaderDragLeave(key: string) {
  if (dragOverColumnKey.value === key) {
    dragOverColumnKey.value = null
  }
}

function onHeaderDrop(targetKey: string, event: DragEvent) {
  const sourceKey = draggingColumnKey.value || event.dataTransfer?.getData('text/plain')
  if (sourceKey) {
    moveColumnKey(sourceKey, targetKey)
  }
  draggingColumnKey.value = null
  dragOverColumnKey.value = null
}

function onHeaderDragEnd() {
  draggingColumnKey.value = null
  dragOverColumnKey.value = null
}

function headerDndClass(key: string): string {
  if (dragOverColumnKey.value === key) return 'bg-primary/15'
  if (draggingColumnKey.value === key) return 'opacity-60'
  return 'cursor-grab active:cursor-grabbing'
}

const refresh = () => {
  page.value = 1
  if (isLocal.value) emit('refresh')
  fetchData()
}

const prevPage = () => {
  if (page.value > 1) {
    page.value--
    fetchData()
  }
}

const nextPage = () => {
  if (hasNextPage.value) {
    page.value++
    fetchData()
  }
}

const setPage = (p: number) => {
  const totalP = Math.max(1, totalPages.value || 1)
  const next = Math.min(Math.max(1, Math.trunc(p)), totalP)
  if (next === page.value) return
  page.value = next
  fetchData()
}

function setPagingMode(mode: 'pages' | 'more') {
  if (!loadMoreEnabled.value || pagingMode.value === mode) return
  pagingMode.value = mode
  page.value = 1
  void fetchData()
}

async function loadNextPage() {
  if (pagingMode.value !== 'more') return
  if (loading.value || loadingMore.value || !hasNextPage.value) return
  page.value += 1
  await fetchData({ append: true })
}

const applyGotoPage = () => {
  setPage(gotoPage.value)
}

const applySelectPage = () => {
  setPage(pageSelect.value)
}

const resolveValue = (item: T, path: string): any => {
  return path.includes('.')
      ? path.split('.').reduce((acc: any, part) => acc?.[part], item) ?? '—'
      : (item as any)[path] ?? '—'
}

function isColumnSortable(col: Column): boolean {
  if (col.sortable === false) return false
  if (col.type === 'mediafile') return false
  return true
}

function sortPrimitiveForCompare(v: unknown): string | number {
  if (v == null || v === '—') return ''
  if (typeof v === 'number' && Number.isFinite(v)) return v
  if (typeof v === 'boolean') return v ? 1 : 0
  if (typeof v === 'string') {
    const s = v.trim()
    if (s === '') return ''
    const n = Number(s.replace(',', '.'))
    if (!Number.isNaN(n) && Number.isFinite(n) && /^-?\d/.test(s)) return n
    return s.toLowerCase()
  }
  if (typeof v === 'object' && v !== null && 'value' in (v as object)) {
    return sortPrimitiveForCompare((v as { value: unknown }).value)
  }
  return String(v)
}

function compareRowsByColumnKey(a: T, b: T, colKey: string): number {
  const va = sortPrimitiveForCompare(resolveValue(a, colKey))
  const vb = sortPrimitiveForCompare(resolveValue(b, colKey))
  if (typeof va === 'number' && typeof vb === 'number') {
    if (va === vb) return 0
    return va < vb ? -1 : 1
  }
  return String(va).localeCompare(String(vb), undefined, { numeric: true, sensitivity: 'base' })
}

function toggleColumnSort(colKey: string) {
  const col = columnsByKey.value.get(colKey)
  if (!col || !isColumnSortable(col)) return
  if (clientSortKey.value !== colKey) {
    clientSortKey.value = colKey
    clientSortAsc.value = true
    return
  }
  // та же колонка: asc → desc → сброс
  if (clientSortAsc.value) {
    clientSortAsc.value = false
  } else {
    clientSortKey.value = null
    clientSortAsc.value = true
  }
}

const displayedItems = computed<T[]>(() => {
  const base = items.value
  const key = clientSortKey.value
  if (!key || base.length <= 1) return base
  const col = columnsByKey.value.get(key)
  if (!col || !isColumnSortable(col)) return base
  const dir = clientSortAsc.value ? 1 : -1
  return [...base].sort((a, b) => dir * compareRowsByColumnKey(a, b, key))
})

const hasColumnSlot = (key: string) => Boolean(slots[key])

const resolveMediaList = (item: T, col: Column): Array<Record<string, any>> => {
  const resolved = typeof col.mediaResolver === 'function' ? col.mediaResolver(item) : resolveValue(item, col.key)
  if (Array.isArray(resolved)) {
    return resolved.filter((x): x is Record<string, any> => Boolean(x && typeof x === 'object'))
  }
  if (resolved && typeof resolved === 'object') return [resolved as Record<string, any>]
  return []
}

const resolveMedia = (item: T, col: Column): Record<string, any> | null => {
  const list = resolveMediaList(item, col)
  if (list.length) return list[0]
  const direct = resolveValue(item, col.key)
  if (direct && typeof direct === 'object') return direct
  return null
}

const mediaUrlFrom = (media: Record<string, any> | null): string => {
  const path = resolveCdnMedia(String(media?.storage_url || media?.url || ''))
  if (!path) return ''
  if (/^https?:\/\//i.test(path)) return path
  const baseURL = String((props.client as any)?.defaults?.baseURL || '')
  const origin = baseURL.replace(/\/api\/v1\/?$/, '')
  return `${origin}${path.startsWith('/') ? path : `/${path}`}`
}

const mediaKindFrom = (media: Record<string, any> | null): 'image' | 'video' | 'audio' | 'other' => {
  const kind = String(media?.kind || '').toLowerCase()
  const mime = String(media?.mime_type || '').toLowerCase()
  if (kind === 'image' || mime.startsWith('image/')) return 'image'
  if (kind === 'video' || mime.startsWith('video/')) return 'video'
  if (kind === 'audio' || mime.startsWith('audio/')) return 'audio'
  return 'other'
}

const mediaCellKind = (item: T, col: Column) => mediaKindFrom(resolveMedia(item, col))
const mediaCellUrl = (item: T, col: Column) => mediaUrlFrom(resolveMedia(item, col))
const mediaCellCount = (item: T, col: Column) => resolveMediaList(item, col).length

const currentGalleryMedia = computed<Record<string, any> | null>(() => {
  if (!previewGallery.value.length) return null
  const idx = Math.min(Math.max(0, previewIndex.value), previewGallery.value.length - 1)
  return previewGallery.value[idx] || null
})

const openMediaPreview = (item: T, col: Column) => {
  const list = resolveMediaList(item, col)
  const media = list[0] || null
  const url = mediaUrlFrom(media)
  if (!url) return
  previewGallery.value = list
  previewIndex.value = 0
  previewUrl.value = url
  previewKind.value = mediaKindFrom(media)
  previewOpen.value = true
}

const setPreviewByIndex = (idx: number) => {
  if (!previewGallery.value.length) return
  const max = previewGallery.value.length - 1
  const next = Math.min(Math.max(0, idx), max)
  previewIndex.value = next
  const media = previewGallery.value[next]
  previewUrl.value = mediaUrlFrom(media)
  previewKind.value = mediaKindFrom(media)
}

const prevPreview = () => setPreviewByIndex(previewIndex.value - 1)
const nextPreview = () => setPreviewByIndex(previewIndex.value + 1)

onMounted(async () => {
  if (typeof props.fixedLimit === 'number') {
    const normalizedFixedLimit = Math.trunc(props.fixedLimit)
    limit.value = Math.min(100, Math.max(1, normalizedFixedLimit))
  }
  initFilters()
  initColumnsVisibility()
  if (props.filtersConfig?.length) {
    initEnabledFilterKeys()
  }
  await loadDynamicOptions()
  localFilters.value = hydrateSelectFilterValues(localFilters.value)
  await fetchData()
  emit('filters-changed', { ...localFilters.value })
})

watch(page, (p) => {
  gotoPage.value = p
  pageSelect.value = p
})

watch(
  () => props.columns,
  () => initColumnsVisibility(),
  { deep: true }
)

watch(
  () => props.rows,
  () => {
    if (isLocal.value) syncLocal()
  },
  { deep: true },
)

watch(
  () => JSON.stringify(props.extraParams || {}),
  () => {
    if (isLocal.value) return
    page.value = 1
    void fetchData()
  },
)

// --- автообновление
const refreshIntervalOptions = computed(() => [
  { value: 0, title: t('table.none') },
  { value: 5, title: '5s' },
  { value: 30, title: '30s' },
  { value: 60, title: '1m' },
  { value: 300, title: '5m' },
])
const refreshInterval = ref<{ value: number; title: string }>(refreshIntervalOptions.value[0]);
const refreshOpen = ref(false)

function chooseRefresh(opt: { value: number; title: string }) {
  refreshInterval.value = opt
  refreshOpen.value = false
}

let intervalHandle: number | null = null;

/** Настраивает автообновление */
watch(refreshInterval, (newVal) => {
  if (props.disableAutoRefresh) {
    if (intervalHandle) clearInterval(intervalHandle);
    return;
  }
  if (intervalHandle) clearInterval(intervalHandle);
  if (newVal.value > 0) {
    intervalHandle = window.setInterval(() => {
      refresh();
    }, newVal.value * 1000);
  }
});

onBeforeUnmount(() => {
  if (intervalHandle) clearInterval(intervalHandle);
  for (const timer of Object.values(optionSearchTimers)) window.clearTimeout(timer)
});

watch(limit, (next, prev) => {
  if (typeof props.fixedLimit === 'number') {
    const normalizedFixedLimit = Math.min(100, Math.max(1, Math.trunc(props.fixedLimit)))
    if (next !== normalizedFixedLimit) limit.value = normalizedFixedLimit
    return
  }

  const normalized = Math.min(100, Math.max(1, Math.trunc(Number(next) || 1)))
  if (normalized !== next) {
    limit.value = normalized
    return
  }
  if (normalized === prev) return

  page.value = 1
  fetchData()
})

// Изменения полей фильтров в модалке не триггерят fetch — только кнопка «Сохранить» (applyFiltersModal).

// --- Floating actions menu (Teleport-based, не зависит от overflow таблицы)
const actionsOpen = ref(false)
const actionsCurrentItem = ref<T | null>(null)
const actionsTriggerEl = ref<HTMLElement | null>(null)
const actionsPopupEl = ref<HTMLElement | null>(null)
const actionsStyle = ref<Record<string, string>>({})

const isActionsOpenFor = (item: T): boolean =>
  actionsOpen.value && actionsCurrentItem.value === item

const updateActionsPosition = () => {
  const trigger = actionsTriggerEl.value
  if (!trigger) return
  const r = trigger.getBoundingClientRect()
  const popupWidth = actionsPopupEl.value?.offsetWidth ?? 192
  const popupHeight = actionsPopupEl.value?.offsetHeight ?? 200
  const margin = 8
  const vw = window.innerWidth
  const vh = window.innerHeight
  let top = r.bottom + margin
  if (top + popupHeight > vh - margin) {
    top = Math.max(margin, r.top - popupHeight - margin)
  }
  let left = r.right - popupWidth
  if (left + popupWidth > vw - margin) left = vw - popupWidth - margin
  if (left < margin) left = margin
  actionsStyle.value = { top: `${top}px`, left: `${left}px` }
}

const closeActionsMenu = () => {
  actionsOpen.value = false
  actionsCurrentItem.value = null
  actionsTriggerEl.value = null
}

const toggleActionsMenu = (event: MouseEvent, item: T) => {
  const trigger = event.currentTarget as HTMLElement
  if (actionsOpen.value && actionsCurrentItem.value === item) {
    closeActionsMenu()
    return
  }
  actionsTriggerEl.value = trigger
  actionsCurrentItem.value = item
  actionsOpen.value = true
  nextTick(updateActionsPosition)
}

const onActionClick = (action: Action<T>) => {
  const item = actionsCurrentItem.value
  if (!item) return
  action.handler(item)
  closeActionsMenu()
}

/** DataTable ignores colored btn-* on actions except destructive (btn-error). */
function visibleActions(item: T | null): Action<T>[] {
  if (!item) return []
  return (props.actions || []).filter((action) => !action.show || action.show(item))
}

function actionKey(action: Action<T>): string {
  if (action.id) return action.id
  return typeof action.label === 'string' ? action.label : 'action'
}

function actionText(action: Action<T>, item: T | null): string {
  if (!item) return ''
  return typeof action.label === 'function' ? action.label(item) : action.label
}

function actionClass(action: Action<T>, item: T | null): string {
  if (!item || action.class == null) return ''
  return typeof action.class === 'function' ? action.class(item) : action.class
}

function onRowClick(ev: MouseEvent, item: T) {
  if (!props.rowClickable) return
  const el = ev.target as HTMLElement | null
  if (el?.closest('a, button, input, textarea, select, label')) return
  emit('row-click', item)
}

function isDestructiveActionClass(cls?: string): boolean {
  if (!cls) return false
  return /\bbtn-error\b|\bbtn-danger\b/i.test(cls)
}

function actionDropdownButtonClass(cls?: string): string {
  const neutral =
    'btn btn-sm btn-ghost w-full justify-start rounded-lg font-normal !shadow-none border-0 text-base-content/90 hover:bg-base-300/70'
  if (isDestructiveActionClass(cls)) {
    return `${neutral} text-error hover:bg-error/10 hover:text-error`
  }
  return neutral
}

function actionMobileButtonClass(cls?: string): string {
  if (isDestructiveActionClass(cls)) {
    return 'btn btn-sm btn-error'
  }
  return 'btn btn-sm rounded-lg btn-ghost font-normal text-base-content/90 border border-base-content/15 hover:bg-base-300/60'
}

const onDocClick = (e: MouseEvent) => {
  const el = e.target as HTMLElement | null
  if (!el?.closest('.dt-refresh-pick')) refreshOpen.value = false
  if (!actionsOpen.value) return
  const target = e.target as Node
  if (actionsPopupEl.value?.contains(target)) return
  if (actionsTriggerEl.value?.contains(target)) return
  closeActionsMenu()
}

const onDocKey = (e: KeyboardEvent) => {
  if (e.key !== 'Escape') return
  refreshOpen.value = false
  if (actionsOpen.value) closeActionsMenu()
}

const onScrollAnywhere = () => {
  if (actionsOpen.value) closeActionsMenu()
}

const onResize = () => {
  if (actionsOpen.value) updateActionsPosition()
}

onMounted(() => {
  document.addEventListener('mousedown', onDocClick)
  document.addEventListener('keydown', onDocKey)
  document.addEventListener('scroll', onScrollAnywhere, true)
  window.addEventListener('resize', onResize)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocClick)
  document.removeEventListener('keydown', onDocKey)
  document.removeEventListener('scroll', onScrollAnywhere, true)
  window.removeEventListener('resize', onResize)
})

defineExpose({ refresh, buildFilterParams, applyExternalFilters, removeExternalFilter, collapseAllSubrows, clearSeriesSelection })
</script>
<style src="vue-multiselect/dist/vue-multiselect.min.css"></style>
<style src="@vuepic/vue-datepicker/dist/main.css"></style>

<style>
.dt-active-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.15rem 0.85rem;
  margin-top: -0.85rem;
  margin-bottom: -0.65rem;
  padding: 0 0.15rem;
  font-size: 11px;
  line-height: 1.35;
  color: color-mix(in srgb, var(--color-base-content) 34%, transparent);
}
.dt-active-filters__item {
  display: inline-flex;
  gap: 0.28rem;
  max-width: 18rem;
  min-width: 0;
}
.dt-active-filters__label::after {
  content: ':';
}
.dt-active-filters__value {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: color-mix(in srgb, var(--color-base-content) 52%, transparent);
}
.dt-load-more {
  display: flex;
  justify-content: center;
  padding: 0.65rem 0.15rem 0.15rem;
}
.dp__theme_dark {
  --dp-background-color: var(--color-elevated) !important;
  --dp-text-color: var(--color-fg) !important;
  --dp-primary-color: var(--color-primary) !important;
  --dp-primary-text-color: var(--color-primary-content) !important;
  --dp-hover-color: color-mix(in srgb, var(--color-primary) 35%, transparent) !important;
  --dp-border-color: var(--hairline) !important;
  border: none;
}

.dp--extended-fixed-end, .dp--extended-fixed-start, .dp__range_between {
  background: var(--color-base-300);
  color: var(--color-base-content) !important;
  border: none;
}
.dp__date_hover_end:hover, .dp__date_hover_start:hover, .dp__date_hover:hover{
  background: var(--color-secondary);
}

.dp__range_end, .dp__range_start, .dp__active_date {
  background: var(--color-primary);
  color: var(--color-primary-content);
}

.dp__action_buttons .dp__action_select {
  background: var(--color-primary);
  color: var(--color-primary-content);
}

.dp__today {
  border: 1px solid var(--color-secondary);
}

/* ===== mindad datepicker: app-styled, mobile-friendly ===== */
.mindad-datepicker {
  --dp-font-family: inherit;
  --dp-border-radius: 0.5rem;
  --dp-cell-border-radius: 0.375rem;
  --dp-menu-padding: 8px;
  --dp-font-size: 12px;
  --dp-preview-font-size: 12px;
  --dp-time-font-size: 14px;
}

/* В модалке фильтров: календарь в потоке документа (не попап), без фокуса на text-input → нет клавиатуры на мобиле */
.mindad-datepicker--modal-inline .dp__main {
  width: 100%;
  max-width: 100%;
}
.mindad-datepicker--modal-inline .dp__outer_menu_wrap {
  width: 100%;
}
.mindad-datepicker--modal-inline .dp__menu {
  position: static !important;
  transform: none !important;
  left: auto !important;
  top: auto !important;
  width: 100% !important;
  max-width: 100% !important;
  margin: 0.35rem 0 0;
  box-shadow: none !important;
  border: none !important;
  background: transparent !important;
  border-radius: 0.5rem;
}
.mindad-datepicker--modal-inline .dp__menu_inner {
  padding: 0.25rem 0 0;
  background: transparent !important;
  border: none !important;
  box-shadow: none !important;
}
.mindad-datepicker--modal-inline .dp__month_year_wrap {
  background: transparent !important;
  border: none !important;
  box-shadow: none !important;
}
.mindad-datepicker--modal-inline .dp__inner_nav {
  color: var(--color-primary);
  background: transparent !important;
  border: none !important;
  box-shadow: none !important;
}
.mindad-datepicker--modal-inline .dp__inner_nav svg {
  color: inherit;
}
.mindad-datepicker--modal-inline .dp__inner_nav:hover:not(.dp__inner_nav_disabled) {
  background: color-mix(in srgb, var(--color-primary) 22%, transparent) !important;
  color: var(--color-primary);
}
.mindad-datepicker--modal-inline .dp__inner_nav_disabled {
  opacity: 0.25;
}
/* На всякий случай скрываем блок времени, если библиотека его дорисует */
.mindad-datepicker--modal-inline .dp__time_picker_inline_container,
.mindad-datepicker--modal-inline .dp__overlay_container.dp__time_picker_overlay_container {
  display: none !important;
}
.mindad-datepicker--modal-inline .dp__input_wrap {
  display: none;
}
.mindad-datepicker .dp__input {
  min-height: 42px;
  background: var(--color-input);
  color: var(--color-fg);
  border: 1px solid var(--hairline);
  border-radius: 0.75rem;
  font-size: 0.875rem;
  --dp-input-padding: 0.55rem 2rem 0.55rem 0.75rem;
  transition: border-color 0.12s ease, box-shadow 0.12s ease;
}
.mindad-datepicker .dp__input:hover {
  border-color: var(--hairline-strong);
}
.mindad-datepicker .dp__input:focus {
  border-color: color-mix(in srgb, var(--color-pink-2) 70%, transparent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-primary) 18%, transparent);
}
.mindad-datepicker .dp__menu {
  background: var(--color-base-200);
  color: var(--color-base-content);
  border: 1px solid color-mix(in srgb, var(--color-base-content) 12%, transparent);
  box-shadow: 0 10px 30px -10px rgba(0, 0, 0, 0.4);
  border-radius: 0.75rem;
}
.mindad-datepicker .dp__calendar_header_item,
.mindad-datepicker .dp__calendar_header {
  color: color-mix(in srgb, var(--color-base-content) 60%, transparent);
  font-weight: 600;
  text-transform: uppercase;
  font-size: 10px;
}
.mindad-datepicker .dp__cell_inner {
  border-radius: var(--dp-cell-border-radius);
}
.mindad-datepicker .dp__action_buttons .dp__action_select,
.mindad-datepicker .dp__action_buttons .dp__action_cancel {
  border-radius: 0.5rem;
  padding: 4px 14px;
  font-size: 12px;
}
.mindad-datepicker .dp__time_col,
.mindad-datepicker .dp__time_input {
  font-size: 14px;
  font-weight: 500;
}
.mindad-datepicker .dp__time_col_block {
  padding: 0 4px;
}
.mindad-datepicker .dp__inc_dec_button {
  border-radius: 0.375rem;
}
.mindad-datepicker .dp__inc_dec_button:hover {
  background: color-mix(in srgb, var(--color-primary) 18%, transparent);
}

/* Дополнительно для версии с временем — компактнее на мобилке */
.mindad-datepicker--with-time .dp__menu_inner {
  padding: 4px;
}

/* Мобильная адаптация: на узком экране меню разворачивается во весь экран,
   а ячейки/кнопки времени становятся крупнее для удобного тапа. */
@media (max-width: 640px) {
  .mindad-datepicker:not(.mindad-datepicker--modal-inline) .dp__menu {
    position: fixed !important;
    left: 50% !important;
    top: 50% !important;
    transform: translate(-50%, -50%) !important;
    width: min(94vw, 360px);
    max-width: 94vw;
    max-height: 88vh;
    overflow: auto;
    z-index: 100;
  }
  .mindad-datepicker:not(.mindad-datepicker--modal-inline) .dp__overlay {
    width: 100% !important;
  }
  .mindad-datepicker:not(.mindad-datepicker--modal-inline) .dp__cell_inner {
    height: 36px;
    width: 36px;
    line-height: 36px;
    font-size: 13px;
  }
  .mindad-datepicker:not(.mindad-datepicker--modal-inline) .dp__time_col_block {
    padding: 0 8px;
  }
  .mindad-datepicker:not(.mindad-datepicker--modal-inline) .dp__inc_dec_button {
    height: 36px;
    width: 36px;
  }
  .mindad-datepicker:not(.mindad-datepicker--modal-inline) .dp__time_input {
    height: 40px;
    font-size: 16px;
  }
  /* Затемнение фона под мобильным меню датапикера */
  body:has(.mindad-datepicker:not(.mindad-datepicker--modal-inline) .dp__menu) > *:not(.dp__menu)::after {
    content: none;
  }
}
/* Уменьшим текст и кнопки внутри модалки фильтров, чтобы выглядело компактно. */
.filters-modal .modal-box .chk {
  width: 1rem;
  height: 1rem;
}
.filters-modal .modal-box .input-field {
  font-size: 13px;
}
/* Подсаживаем мультиселект внутри модалки на компактные размеры. */
.filters-modal-box .multiselect {
  font-size: 13px;
}

/* Заголовок-аккордеон группы фильтров */
.filters-group-toggle {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 6px;
  margin-top: 2px;
  border-radius: 6px;
  background: transparent;
  border: none;
  cursor: pointer;
  text-align: left;
  color: color-mix(in srgb, var(--color-base-content) 70%, transparent);
  transition: background-color 0.15s ease, color 0.15s ease;
}
.filters-group-toggle:hover {
  background: color-mix(in srgb, var(--color-base-content) 6%, transparent);
  color: var(--color-base-content);
}
.filters-group-toggle:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--color-primary) 60%, transparent);
  outline-offset: 1px;
}
.filters-group-chevron {
  flex-shrink: 0;
  color: color-mix(in srgb, var(--color-base-content) 55%, transparent);
}
.filters-group-label {
  text-transform: uppercase;
  letter-spacing: 0.06em;
  font-size: 10px;
  font-weight: 700;
  white-space: nowrap;
}
.filters-group-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 16px;
  height: 16px;
  padding: 0 5px;
  border-radius: 9999px;
  background: color-mix(in srgb, var(--color-primary) 22%, transparent);
  color: var(--color-primary);
  font-size: 9px;
  font-weight: 700;
  line-height: 1;
}
.filters-group-divider {
  flex: 1;
  height: 1px;
  background: color-mix(in srgb, var(--color-base-content) 10%, transparent);
  margin-left: 2px;
}

/* DataTable: integrated multiselect inside auto-refresh control */
.dt-toolbar,
.dt-toolbar-row {
  overflow: visible;
  position: relative;
  z-index: 1;
}
.dt-control {
  --dt-h: 2.5rem; /* h-10 */
  position: relative;
  z-index: 1;
  overflow: visible;
}
.dt-control--refresh {
  z-index: 2;
  overflow: visible !important;
}
.dt-control:has(.multiselect--active),
.dt-control--refresh:has(.multiselect--active) {
  z-index: 3;
}
.dt-refresh-select.multiselect,
.dt-control .dt-refresh-select.multiselect {
  min-height: var(--dt-h);
  height: var(--dt-h);
  width: 96px;
  min-width: 0;
  overflow: visible !important;
  box-shadow: none !important;
}
@media (max-width: 767.98px) {
  .dt-control .dt-refresh-select.multiselect {
    width: 100%;
    flex: 1 1 0%;
  }
}
.dt-control .dt-refresh-select .multiselect__tags {
  min-height: var(--dt-h);
  height: var(--dt-h);
  padding: 0 28px 0 10px;
  background: transparent !important;
  border: 0 !important;
  border-radius: 0 0.5rem 0.5rem 0;
  display: flex;
  align-items: center;
}
.dt-control .dt-refresh-select .multiselect__single,
.dt-control .dt-refresh-select .multiselect__placeholder {
  padding: 0;
  margin: 0;
  font-size: 13px;
  line-height: 1;
  background: transparent !important;
}
.dt-control .dt-refresh-select .multiselect__select {
  height: var(--dt-h);
  padding: 0;
  width: 28px;
}
.dt-control .dt-refresh-select .multiselect__content-wrapper {
  position: absolute !important;
  left: 0 !important;
  right: auto !important;
  top: 100% !important;
  bottom: auto !important;
  min-width: 8rem !important;
  width: max(100%, 8rem) !important;
  max-height: 240px;
  border-radius: 0.5rem;
  border: 1px solid color-mix(in srgb, var(--color-base-content) 12%, transparent) !important;
  background: var(--color-base-200) !important;
  box-shadow: 0 12px 28px rgb(0 0 0 / 0.4);
  margin-top: 4px;
  z-index: 200 !important;
  overflow: auto;
}

.dsp-dt dialog.modal[open] {
  position: fixed;
  inset: 0;
  z-index: 80;
  display: grid;
  place-items: start center;
  width: 100vw;
  height: 100vh;
  max-width: none;
  max-height: none;
  margin: 0;
  padding: 1rem;
  border: 0;
  background: transparent;
  overflow: auto;
  color: var(--color-fg);
}
.dsp-dt dialog.modal .modal-box {
  position: relative;
  z-index: 2;
  margin-top: 4vh;
  background: color-mix(in srgb, var(--color-base-300) 50%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-base-content) 10%, transparent);
  border-radius: 1rem;
  box-shadow: 0 16px 40px rgb(0 0 0 / 0.35);
  backdrop-filter: blur(40px);
  -webkit-backdrop-filter: blur(40px);
}
.dsp-dt dialog.modal .modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1;
}
.dsp-dt dialog.modal .modal-backdrop button {
  width: 100%;
  height: 100%;
  border: 0;
  background: color-mix(in srgb, var(--color-base-100) 72%, transparent);
  color: transparent;
}
.dsp-dt .btn-sm {
  min-height: 2.5rem;
  padding: 0.4rem 0.75rem;
  font-size: 0.75rem;
  border-radius: 0.75rem;
}
@media (max-width: 767.98px) {
  .dsp-dt .dt-toolbar-row {
    min-width: 0;
  }
  .dsp-dt .dt-control > span {
    flex-shrink: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dsp-dt .dt-toolbar .btn {
    overflow: hidden;
    padding-inline: 0.45rem;
  }
  .dsp-dt .dt-toolbar .btn > span {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dsp-dt .dt-refresh-pick {
    min-width: 0;
    flex: 1 1 auto;
  }
  .dsp-dt .dt-refresh-native {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    padding-inline: 0.4rem;
  }
  .dsp-dt .join {
    display: flex;
    width: 100%;
    max-width: 100%;
  }
  .dsp-dt .join > .btn {
    display: block;
    flex: 1 1 auto;
    min-width: max-content;
    overflow: visible;
    text-align: center;
    padding-inline: 0.85rem;
    white-space: nowrap;
  }
  .dsp-dt .join > input,
  .dsp-dt .join > .input {
    flex: 1 1 0;
    width: auto;
    min-width: 0;
    max-width: none;
  }
  .dsp-dt .join > span {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dsp-dt .dt-load-more .btn {
    display: block;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    text-align: center;
    padding-inline: 0.85rem;
  }
  .dsp-dt .dt-mini {
    max-width: 100%;
    overflow-wrap: anywhere;
    text-align: center;
  }
}
.dsp-dt .btn-xs {
  min-height: 1.75rem;
  padding: 0.2rem 0.55rem;
  font-size: 0.75rem;
  border-radius: 0.6rem;
}
.dsp-dt .btn-square {
  width: 1.75rem;
  padding: 0;
}
.dsp-dt .btn-outline.btn-error {
  background: transparent;
  color: #fb7185;
  border: 1px solid rgba(251, 113, 133, 0.7);
  box-shadow: none;
}
.dsp-dt .badge {
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  padding: 0 0.4rem;
  font-size: 0.65rem;
  line-height: 1.3;
  background: var(--fill-soft);
}
.dsp-dt .badge-primary {
  background: color-mix(in srgb, var(--color-primary) 25%, transparent);
  color: var(--color-primary-content);
}
.dsp-dt .chk {
  width: 1rem;
  height: 1rem;
}
.dsp-dt .join {
  display: inline-flex;
  align-items: stretch;
  overflow: hidden;
  border: 1px solid var(--hairline);
  border-radius: 0.75rem;
  background: color-mix(in oklab, var(--color-card) 70%, transparent);
}
.dsp-dt .join > .btn,
.dsp-dt .join > .join-item.btn {
  border: 0;
  border-radius: 0;
  box-shadow: none;
  background: transparent;
}
.dsp-dt .join > .btn-ghost {
  border: 0;
  background: transparent;
}
.dsp-dt .join > .btn.btn-primary {
  background: var(--color-primary);
  color: var(--color-primary-content);
  box-shadow: none;
}
.dsp-dt .join > .btn:hover:not(:disabled),
.dsp-dt .join > .btn:active:not(:disabled) {
  transform: none;
}
.dsp-dt .join > .btn.btn-primary::after {
  opacity: 0;
}
.dsp-dt .join > .btn:disabled,
.dsp-dt .join > .btn:disabled:hover {
  cursor: default;
  transform: none;
  filter: none;
  box-shadow: none;
  opacity: 0.35;
}
.dsp-dt .dt-refresh-pick {
  position: relative;
  display: flex;
  align-items: stretch;
  min-width: 0;
  flex: 1 1 auto;
}
@media (min-width: 768px) {
  .dsp-dt .dt-refresh-pick {
    min-width: 6.5rem;
    flex: none;
  }
}
.dsp-dt .dt-refresh-native {
  height: 100%;
  width: 100%;
  border: 0;
  background: transparent;
  color: var(--color-fg);
  padding: 0 0.75rem;
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-align: left;
  cursor: pointer;
}
.dsp-dt .dt-refresh-menu {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  z-index: 4;
  min-width: 100%;
  padding: 0.25rem;
  border-radius: 0.75rem;
  border: 1px solid var(--hairline);
  background: var(--color-elevated);
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.45);
}
.dsp-dt .dt-refresh-option {
  display: block;
  width: 100%;
  border: 0;
  border-radius: 0.5rem;
  background: transparent;
  color: var(--color-fg);
  padding: 0.4rem 0.7rem;
  font-size: 0.75rem;
  font-weight: 600;
  text-align: left;
  cursor: pointer;
}
.dsp-dt .dt-refresh-option:hover,
.dsp-dt .dt-refresh-option.is-on {
  background: color-mix(in srgb, var(--color-primary) 18%, transparent);
  color: var(--color-primary-content);
}
.dsp-dt .dt-mini {
  display: inline-flex;
  align-items: center;
  padding: 0.3rem 0.7rem;
  border-radius: 0.7rem;
  border: 1px solid var(--hairline-strong);
  background: var(--fill-faint);
  color: var(--color-fg);
  font-size: 0.75rem;
  font-weight: 600;
  line-height: 1.2;
}
.dsp-dt .dt-mini--danger {
  border-color: rgba(251, 113, 133, 0.45);
  background: rgba(239, 68, 68, 0.14);
  color: #fca5a5;
}
.dt-menu-item {
  display: flex;
  width: 100%;
  align-items: center;
  padding: 0.45rem 0.75rem;
  border: 0;
  border-radius: 0.55rem;
  background: transparent;
  color: var(--color-fg);
  font-size: 0.875rem;
  font-weight: 500;
  text-align: left;
  cursor: pointer;
}
.dt-menu-item:hover {
  background: var(--fill-faint);
}
.dt-menu-item--danger {
  color: #fb7185;
}
.dsp-dt .join > .input,
.dsp-dt .join > input {
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
}
.dsp-dt .dt-modal-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
  margin-top: 1rem;
  padding-top: 0.25rem;
}
.dsp-dt .dt-modal-actions .btn {
  min-width: 7.5rem;
  min-height: 2.5rem;
}
.dsp-dt th,
.dsp-dt td {
  border: 0;
}
.dsp-dt table {
  border-collapse: collapse;
}
</style>