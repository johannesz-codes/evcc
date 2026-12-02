<template>
	<form class="mb-4" :aria-labelledby="`boostBlockPeriods_${loadpointId}`" @submit.prevent="save">
		<h6 :id="`boostBlockPeriods_${loadpointId}`">{{ $t("main.boostBlockPeriods.title") }}</h6>
		<p class="text-muted small mb-3">{{ $t("main.boostBlockPeriods.description") }}</p>

		<fieldset :disabled="saving">
			<ul v-if="rows.length" class="list-unstyled vstack gap-3">
				<li v-for="row in rows" :key="row.id" class="border rounded p-3">
					<div class="row g-2 align-items-start">
						<div class="col-6 col-md-3">
							<label class="form-label" :for="formId(row.id, 'start')">
								{{ $t("main.boostBlockPeriods.start") }}
							</label>
							<input
								:id="formId(row.id, 'start')"
								v-model="row.start"
								type="time"
								class="form-control"
								required
							/>
						</div>
						<div class="col-6 col-md-3">
							<label class="form-label" :for="formId(row.id, 'end')">
								{{ $t("main.boostBlockPeriods.end") }}
							</label>
							<input
								:id="formId(row.id, 'end')"
								v-model="row.end"
								:class="{ 'is-invalid': row.start === row.end }"
								type="time"
								class="form-control"
								required
							/>
							<div v-if="row.start === row.end" class="invalid-feedback">
								{{ $t("main.boostBlockPeriods.sameTime") }}
							</div>
						</div>
						<div class="col-md-6">
							<label class="form-label" :for="formId(row.id, 'weekdays')">
								{{ $t("main.chargingPlan.weekdays") }}
							</label>
							<MultiSelect
								:id="formId(row.id, 'weekdays')"
								:model-value="row.weekdays"
								:options="dayOptions"
								:select-all-label="$t('main.chargingPlan.selectAll')"
								@update:model-value="row.weekdays = $event"
							>
								{{ weekdayLabel(row.weekdays) }}
							</MultiSelect>
						</div>
					</div>
					<div class="d-flex justify-content-between align-items-center mt-3">
						<div class="form-check form-switch">
							<input
								:id="formId(row.id, 'active')"
								v-model="row.active"
								type="checkbox"
								role="switch"
								class="form-check-input"
							/>
							<label class="form-check-label" :for="formId(row.id, 'active')">
								{{ $t("main.chargingPlan.active") }}
							</label>
						</div>
						<button
							type="button"
							class="btn btn-sm btn-outline-secondary border-0"
							@click="remove(row.id)"
						>
							{{ $t("main.chargingPlan.remove") }}
						</button>
					</div>
				</li>
			</ul>

			<div class="d-flex justify-content-between gap-2">
				<button type="button" class="btn btn-sm btn-outline-primary" @click="add">
					{{ $t("main.boostBlockPeriods.add") }}
				</button>
				<button type="submit" class="btn btn-sm btn-primary" :disabled="!canSave">
					{{ $t("config.general.save") }}
				</button>
			</div>
		</fieldset>
	</form>
</template>

<script lang="ts">
import { defineComponent, type PropType } from "vue";
import api from "@/api";
import formatter from "@/mixins/formatter";
import type { BoostBlockPeriod } from "@/types/evcc";
import deepEqual from "@/utils/deepEqual";
import MultiSelect from "../Helper/MultiSelect.vue";

interface PeriodRow {
	id: number;
	start: string;
	end: string;
	weekdays: number[];
	active: boolean;
}

const ALL_WEEKDAYS = [0, 1, 2, 3, 4, 5, 6];

export default defineComponent({
	components: { MultiSelect },
	mixins: [formatter],
	props: {
		loadpointId: { type: String, required: true },
		periods: { type: Array as PropType<BoostBlockPeriod[]>, required: true },
	},
	data() {
		return {
			rows: this.periods.map((period, id): PeriodRow => ({
				id,
				start: period.start,
				end: period.end,
				weekdays: [...(period.weekdays ?? ALL_WEEKDAYS)],
				active: !period.disabled,
			})),
			nextId: this.periods.length,
			saving: false,
		};
	},
	computed: {
		dayOptions() {
			return this.getWeekdaysList("long");
		},
		canSave() {
			return (
				this.rows.every(
					({ start, end, weekdays }) => start && end && start !== end && weekdays.length
				) &&
				!deepEqual(
					this.payload,
					this.periods.map((period) => this.normalize(period))
				)
			);
		},
		payload(): BoostBlockPeriod[] {
			return this.rows.map(({ start, end, weekdays, active }) =>
				this.normalize({ start, end, weekdays, disabled: !active })
			);
		},
	},
	methods: {
		formId(id: number, field: string) {
			return `boostBlockPeriod_${this.loadpointId}_${id}_${field}`;
		},
		weekdayLabel(weekdays: number[]) {
			return weekdays.length
				? this.fmtWeekdaysRange(weekdays)
				: this.$t("main.boostBlockPeriods.selectWeekdays");
		},
		normalize({ start, end, weekdays, disabled }: BoostBlockPeriod): BoostBlockPeriod {
			return {
				start,
				end,
				...(weekdays && weekdays.length < ALL_WEEKDAYS.length
					? { weekdays: [...weekdays].sort((a, b) => a - b) }
					: {}),
				...(disabled ? { disabled } : {}),
			};
		},
		add() {
			this.rows.push({
				id: this.nextId++,
				start: "06:00",
				end: "09:00",
				weekdays: [...ALL_WEEKDAYS],
				active: true,
			});
		},
		remove(id: number) {
			this.rows = this.rows.filter((row) => row.id !== id);
		},
		async save() {
			if (!this.canSave || this.saving) return;
			this.saving = true;
			try {
				await api.post(`loadpoints/${this.loadpointId}/boostblockperiods`, this.payload);
			} catch {
				// The API interceptor displays the error and the form stays editable.
			} finally {
				this.saving = false;
			}
		},
	},
});
</script>
