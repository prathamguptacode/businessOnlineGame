import { Image, ScrollView, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { colors } from "../colors";

function Profile() {
  return (
    <View style={{ flex: 1 }}>
      {/* Header */}
      <View style={{ backgroundColor: "white" }}>
        <SafeAreaView edges={["top", "right", "left"]}>
          <NameBar />
        </SafeAreaView>
      </View>

      {/* Main Content */}
      <View style={{ flex: 1, paddingHorizontal: 12, paddingTop: 16 }}>
        <FortuneBar />
        <LeaderBoard />
      </View>
    </View>
  );
}

export default Profile;

function NameBar() {
  return (
    <View
      style={{
        flexDirection: "row",
        alignItems: "center",
        gap: 8,
        paddingHorizontal: 12,
        marginBottom: 8,
      }}
    >
      <Image
        source={require("../../../assets/images/profile.webp")}
        style={{ height: 50, width: 50, borderRadius: 30 }}
      />

      <View>
        <Text style={{ fontSize: 18, fontWeight: 600, color: colors.fontColor }}>
          Pratham Gupta
        </Text>
        <Text style={{ color: colors.fontColor }}>
          prathamgupta.wk@gmail.com
        </Text>
      </View>
    </View>
  );
}

function FortuneBar() {
  return (
    <View>
      <View
        style={{
          flexDirection: "row",
          justifyContent: "space-between",
          alignItems: "center",
        }}
      >
        <Text style={{ fontSize: 28, fontWeight: "900", color: colors.fontColor }}>
          Net Worth:
        </Text>
        <Text style={{ fontSize: 30, fontWeight: "900", color: "#222222" }}>
          ₹99,21,373
        </Text>
      </View>

      <View>
        <View style={{ marginVertical: 8 }}>
          <Text style={{ color: colors.fontColor, marginVertical: 4 }}>
            Distribution
          </Text>
          <View
            style={{
              backgroundColor: "#ffb3ba",
              width: "100%",
              height: 20,
              borderRadius: 8,
            }}
          />
        </View>

        <View
          style={{
            marginVertical: 8,
            flexWrap: "wrap",
            flexDirection: "row",
            gap: 12,
          }}
        >
          <Box color="#ffb3ba" title="Balance" amt={2321} />
          <Box color="#ffdfba" title="Real Estate" amt={2321} />
          <Box color="#eeeeba" title="Business" amt={2321} />
          <Box color="#baeec9" title="Cars" amt={2321} />
          <Box color="#bae1ff" title="Stocks" amt={2321} />
          <Box color="#DBB1E1" title="Crypto" amt={2321} />
        </View>
      </View>
    </View>
  );
}

function Box({
  color,
  title,
  amt,
}: {
  color: string;
  title: string;
  amt: number;
}) {
  return (
    <View
      style={{
        flexBasis: "48%",
        height: 60,
        flexDirection: "row",
        gap: 8,
        alignItems: "center",
        borderRadius: 8,
        // backgroundColor: "#e6e6e6",
        backgroundColor: "white",
        overflow: "hidden",
      }}
    >
      <View style={{ width: 30, height: 60, backgroundColor: color }} />
      <View>
        <Text style={{ color: colors.fontColor }}>{title}</Text>
        <Text style={{ fontSize: 16, fontWeight: "600" }}>₹{amt}</Text>
      </View>
    </View>
  );
}

function LeaderBoard() {
  return (
    <View style={{ flex: 1, paddingTop: 18 }}>
      <Text style={{ color: colors.fontColor, marginVertical: 4 }}>
        Leaderboard
      </Text>

      <ScrollView
        style={{ flex: 1, paddingTop: 4 }}
      >
        {Array.from({ length: 15 }).map((_, index) => (
          <LeaderCard key={index} />
        ))}
      </ScrollView>
    </View>
  );
}

function LeaderCard() {
  return (
    <View
      style={{
        backgroundColor: "white",
        flexDirection: "row",
        alignItems: "center",
        gap: 4,
        padding: 8,
        borderRadius: 8,
        marginBottom: 12,
      }}
    >
      <Image
        source={require("../../../assets/images/profile.webp")}
        style={{ height: 40, width: 40, borderRadius: 30 }}
      />

      <Text
        style={{
          color: colors.fontColor,
          fontWeight: "500",
          fontSize: 16,
        }}
      >
        Pratham Gupta
      </Text>

      <Text style={{ marginLeft: "auto", fontWeight: "700", fontSize: 16 }}>
        25Crore
      </Text>
    </View>
  );
}

