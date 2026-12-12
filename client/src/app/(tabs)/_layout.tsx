import { NativeTabs } from 'expo-router/native-tabs';
import { colors } from '../colors';

export default function TabLayout() {
  return (
    <NativeTabs
      labelVisibilityMode="labeled"
      tintColor={colors.primary}
      backgroundColor="#FFFFFF"
      indicatorColor={colors.primaryHover}
      rippleColor="rgba(22, 163, 74, 0.20)"
    >
      <NativeTabs.Trigger name="stock">
        <NativeTabs.Trigger.Label>Stocks</NativeTabs.Trigger.Label>
        <NativeTabs.Trigger.Icon
          sf="chart.line.uptrend.xyaxis"
          md="trending_up"
        />
      </NativeTabs.Trigger>

      <NativeTabs.Trigger name="business">
        <NativeTabs.Trigger.Label>Business</NativeTabs.Trigger.Label>
        <NativeTabs.Trigger.Icon
          sf="storefront"
          md="store"
        />
      </NativeTabs.Trigger>

      <NativeTabs.Trigger name="index">
        <NativeTabs.Trigger.Label>Earn</NativeTabs.Trigger.Label>
        <NativeTabs.Trigger.Icon
          sf="indianrupeesign"
          md="currency_rupee"
        />
      </NativeTabs.Trigger>

      <NativeTabs.Trigger name="car">
        <NativeTabs.Trigger.Label>Cars</NativeTabs.Trigger.Label>
        <NativeTabs.Trigger.Icon
          sf="car"
          md="directions_car"
        />
      </NativeTabs.Trigger>

      <NativeTabs.Trigger name="profile">
        <NativeTabs.Trigger.Label>Profile</NativeTabs.Trigger.Label>
        <NativeTabs.Trigger.Icon
          sf="person"
          md="person"
        />
      </NativeTabs.Trigger>

    </NativeTabs>
  );
}
