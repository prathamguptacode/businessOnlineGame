import { Text, View } from "react-native"
import { SafeAreaView } from "react-native-safe-area-context"

function Car() {
  return (
    <View style={{ flex: 1 }}>
      <View>
        <SafeAreaView>
          <Text>Balance: 12312</Text>
        </SafeAreaView>
      </View>
    </View>
  )
}

export default Car 
