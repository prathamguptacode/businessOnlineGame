import { Image, Pressable, ScrollView, Text, View } from "react-native"
import { SafeAreaView } from "react-native-safe-area-context"
import { colors } from "../colors"

function Car() {
  return (
    <View style={{ flex: 1 }}>
      <ScrollView style={{ flex: 1, paddingTop: 8 }}>
        <SafeAreaView edges={["top"]}>
          <Card />
        </SafeAreaView>
        <PurchasedCard />
        <Card />
        <Card />
        <Card />
        <Card />
        <Card />
        <Card />
        <Card />
        <Card />
        <Card />
        <Card />
        <Card />
      </ScrollView>
    </View >
  )
}


function Card() {
  return <View style={{ margin: 12, borderRadius: 8, overflow: "hidden", backgroundColor: "white" }}>
    <View>
      <Image source={require("../../../assets/images/ferrari.jpg")} style={{ width: "100%", height: 200, position: "relative" }} />
      <View style={{ position: "absolute", top: 0, left: 0, width: "100%", height: "100%", zIndex: 10, backgroundColor: "gray", opacity: 0.6 }} />
    </View>
    <View style={{ paddingHorizontal: 12, paddingVertical: 12, }}>
      <Text style={{ fontSize: 24, fontWeight: 800, color: colors.fontColor }}>Ferrari 999 Retro</Text>
      <Text style={{ fontSize: 16, color: "grey" }}>Manual 5L V12</Text>
      <View style={{ backgroundColor: colors.primaryHover, alignSelf: 'flex-start', marginTop: 8, borderRadius: 8, padding: 8 }}>
        <Text style={{ fontWeight: 500 }}>
          Earns 2400 every 12hrs
        </Text>
      </View>
    </View>
    <View style={{ height: 50 }}>
      <Pressable style={{ flex: 1, justifyContent: "center", alignItems: "center", backgroundColor: "hsl(141 84% 83%)" }}>
        <Text style={{ fontSize: 20, fontWeight: 800, color: colors.fontColor }}>Buy for 500000</Text>
      </Pressable>
    </View>
  </View>
}

function PurchasedCard() {
  return <View style={{ margin: 12, borderRadius: 8, overflow: "hidden", backgroundColor: "white" }}>
    <View>
      <Image source={require("../../../assets/images/ferrari.jpg")} style={{ width: "100%", height: 200, position: "relative" }} />
    </View>
    <View style={{ paddingHorizontal: 12, paddingVertical: 12, }}>
      <Text style={{ fontSize: 24, fontWeight: 800, color: colors.fontColor }}>Ferrari 999 Retro</Text>
      <Text style={{ fontSize: 16, color: "grey" }}>Manual 5L V12</Text>
      <View style={{ backgroundColor: colors.primaryHover, alignSelf: 'flex-start', marginTop: 8, borderRadius: 8, padding: 8 }}>
        <Text style={{ fontWeight: 500 }}>
          Earns 2400 every 12hrs
        </Text>
      </View>
    </View>
    <View style={{ height: 10, backgroundColor: "grey" }}>
      <View style={{ height: "100%", backgroundColor: "#FFC067", width: "40%" }} />
    </View>
  </View>

}


export default Car 
