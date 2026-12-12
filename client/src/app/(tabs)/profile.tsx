import { Image, Text, View } from "react-native"
import { SafeAreaView } from 'react-native-safe-area-context';

function Profile() {


  return (
    <SafeAreaView style={{ paddingHorizontal: 12 }}>
      <NameBar />
      <FortuneBar />
    </SafeAreaView>
  )
}

export default Profile


function NameBar() {

  return <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
    <Image source={require("../../../assets/images/profile.webp")} style={{ height: 60, width: 60, borderRadius: 30 }} />
    <View>
      <Text style={{ fontSize: 18, fontWeight: 500 }}>Pratham Gupta</Text>
      <Text>prathamgupta.wk@gmail.com</Text>
    </View>
  </View>

}

function FortuneBar() {

  return <View style={{ marginVertical: 16 }}>
    <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
      <Text style={{ fontSize: 28, fontWeight: 900 }}>Net Worth:</Text>
      <Text style={{ fontSize: 28, fontWeight: 900 }}>₹99,21,373</Text>
    </View>
    <View>

    </View>
  </View>
}
