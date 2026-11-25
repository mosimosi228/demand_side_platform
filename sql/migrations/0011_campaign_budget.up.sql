CREATE TABLE campaign_budget
(
    campaign_id     uuid PRIMARY KEY REFERENCES campaigns (id) ON DELETE CASCADE,
    money_day_left  BIGINT,
    money_all_left  BIGINT,
    show_day_left   BIGINT,
    show_all_left   BIGINT,
    click_day_left  BIGINT,
    click_all_left  BIGINT,
    budget_day      DATE NOT NULL DEFAULT CURRENT_DATE
);

CREATE INDEX idx_campaign_budget_day ON campaign_budget (budget_day);
